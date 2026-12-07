// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Sharing one run of a query among every screen that would run it.

package run

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
The bounds on what is kept. A dashboard's block is a few hundred rows of
figures; these are room for a building full of screens on a few hundred
dashboards, and a fixed ceiling on what that costs, whatever arrives.
*/
const (
	sharedEntries = 512
	sharedBytes   = 16 << 20
	// sharedLargest and sharedRows are the most one result may weigh and be
	// kept: past either, it is read straight through for its caller, as it
	// was before, rather than one large table evicting every dashboard.
	sharedLargest = 1 << 20
	sharedRows    = 10_000
)

/*
shared holds each query's latest result for the live interval of the report
that ran it, and the queries in flight.

Ten screens on one dashboard ask ten times a minute between them; the sources
behind it should see one query per interval, not ten. So a result is kept for
the report's interval, and a request arriving while the same query runs waits
for it rather than starting its own.

What makes two queries the same is the query itself: the dataset, the
statement, and every value bound into it. Row-level security is written into
that statement — the reader's location, department, position — before it gets
here, so two readers share a result exactly when they would have been given
the same rows, and never across a rule that tells them apart. A cache keyed on
anything less would be a data leak; this one is keyed on what the database
would have been asked.

Only reads made for a report on screen are shared — Render says so in the
context. An export, a drill into rows, a scheduled file reads its source as
it always did.

In memory only, bounded in entries and bytes.
*/
type shared struct {
	mu      sync.Mutex
	entries map[string]*kept
	bytes   int
	flights map[string]*flight
}

type kept struct {
	result
	until time.Time
	size  int
}

// result is a query's answer, read whole.
type result struct {
	cols []string
	rows [][]any
}

// flight is a query under way. Its done is a context's, cancelled when the
// read ends, because that wakes every waiter at once — and this package has
// a close of its own, which hides the builtin.
type flight struct {
	done   <-chan struct{}
	finish context.CancelFunc
	res    result
	whole  bool
	err    error

	// Who still wants the answer, under shared.mu. When the last of them hangs
	// up the query is cancelled on the database, as it would be unshared.
	watchers int
	abandon  context.CancelFunc
	// The unshareable rest, for the caller who started the read, and whether
	// that caller has already gone; both under shared.mu.
	rest       *chained
	leaderGone bool
}

// leave is a caller hanging up. The last one out cancels the query, and takes
// the flight off the board so a screen arriving now starts its own rather
// than waiting on one being cancelled.
func (c *shared) leave(key string, f *flight) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f.watchers--
	if f.watchers > 0 {
		return
	}
	if c.flights[key] == f {
		delete(c.flights, key)
	}
	f.abandon()
}

/*
watch makes the caller leave f when ctx ends, and returns what to call as the
caller returns.

Not context.AfterFunc's stop alone. A cancelled context closes its Done before
it starts the functions waiting on it, so a caller woken by Done can return and
stop the leave before it has run: the last screen to hang up then leaves its
query running for nobody. When the stop is what prevented it, the caller
leaves here instead.
*/
func (c *shared) watch(ctx context.Context, key string, f *flight) func() {
	stop := context.AfterFunc(ctx, func() { c.leave(key, f) })
	return func() {
		if stop() && ctx.Err() != nil {
			c.leave(key, f)
		}
	}
}

func newShared() *shared {
	return &shared{entries: map[string]*kept{}, flights: map[string]*flight{}}
}

/*
WithSharing makes the Service share query results among screens asking the
same thing, for each report's live interval. The server's; a test that
changes data between two renders of one report wants each to read it.
*/
func (s *Service) WithSharing() *Service {
	s.shared = newShared()
	s.engines = sharingEngines{inner: s.engines, c: s.shared}
	return s
}

// liveKey carries a report's live interval to the reads made for it.
type liveKey struct{}

func withLive(ctx context.Context, every time.Duration) context.Context {
	return context.WithValue(ctx, liveKey{}, every)
}

func liveFrom(ctx context.Context) (time.Duration, bool) {
	d, ok := ctx.Value(liveKey{}).(time.Duration)
	return d, ok && d > 0
}

// sharingEngines hands out engines whose reads are shared.
type sharingEngines struct {
	inner Engines
	c     *shared
}

func (e sharingEngines) Engine(ctx context.Context, ds definition.Dataset) (Engine, error) {
	eng, err := e.inner.Engine(ctx, ds)
	if err != nil || eng.Executor == nil {
		return eng, err
	}
	b, err := json.Marshal(ds)
	if err != nil {
		return eng, nil
	}
	sum := sha256.Sum256(b)
	eng.Executor = sharingExecutor{inner: eng.Executor, c: e.c, dataset: string(sum[:])}
	return eng, nil
}

type sharingExecutor struct {
	inner   Executor
	c       *shared
	dataset string
}

// Execute answers from a kept result, waits on the same query in flight, or
// runs it and keeps what it read.
func (x sharingExecutor) Execute(ctx context.Context, p query.Plan) (Rows, error) {
	every, live := liveFrom(ctx)
	if !live {
		return x.inner.Execute(ctx, p)
	}
	args, err := json.Marshal(p.Args())
	if err != nil {
		return x.inner.Execute(ctx, p)
	}
	h := sha256.New()
	h.Write([]byte(x.dataset))
	h.Write([]byte{0})
	h.Write([]byte(p.SQL()))
	h.Write([]byte{0})
	h.Write(args)
	key := string(h.Sum(nil))

	c := x.c
	c.mu.Lock()
	if k, ok := c.entries[key]; ok && time.Now().Before(k.until) {
		c.mu.Unlock()
		return &replay{result: k.result}, nil
	}
	if f, ok := c.flights[key]; ok {
		f.watchers++
		c.mu.Unlock()
		defer c.watch(ctx, key, f)()
		select {
		case <-f.done:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		switch {
		case f.err != nil:
			return nil, f.err
		case f.whole:
			return &replay{result: f.res}, nil
		}
		// Too large to share: read for this caller, as before.
		return x.inner.Execute(ctx, p)
	}
	ended, finish := context.WithCancel(context.Background())
	// Not this caller's cancellation alone: others may come to wait on the
	// read, and a screen switched off mid-query should not fail the rest. The
	// read runs on its own, and stops when every caller has hung up.
	reading, abandon := context.WithCancel(context.WithoutCancel(ctx))
	f := &flight{done: ended.Done(), finish: finish, watchers: 1, abandon: abandon}
	c.flights[key] = f
	c.mu.Unlock()
	go x.fly(reading, key, p, f, every)

	defer c.watch(ctx, key, f)()
	select {
	case <-f.done:
	case <-ctx.Done():
		// A result too large to share is this caller's alone; with them
		// gone, it is closed by whichever of the two gets to it second.
		c.mu.Lock()
		f.leaderGone = true
		rest := f.rest
		f.rest = nil
		c.mu.Unlock()
		if rest != nil {
			rest.Close()
		}
		return nil, ctx.Err()
	}
	switch {
	case f.err != nil:
		return nil, f.err
	case f.whole:
		return &replay{result: f.res}, nil
	}
	c.mu.Lock()
	rest := f.rest
	f.rest = nil
	c.mu.Unlock()
	if rest == nil {
		return nil, ctx.Err()
	}
	// The rest is read by this caller alone, so it is theirs to stop: by
	// hanging up, or by closing it.
	hangUp := context.AfterFunc(ctx, abandon)
	rest.done = func() { hangUp(); abandon() }
	return rest, nil
}

// fly is the read behind a flight: it keeps what it read whole, or hands
// what was too large to keep to the caller who started it.
func (x sharingExecutor) fly(ctx context.Context, key string, p query.Plan, f *flight, every time.Duration) {
	_, rest, err := x.read(ctx, p, f)
	c := x.c
	c.mu.Lock()
	if c.flights[key] == f {
		delete(c.flights, key)
	}
	if err == nil && f.whole {
		c.keep(key, f.res, every)
	}
	f.err = err
	gone := f.leaderGone
	if !gone {
		f.rest = rest
	}
	c.mu.Unlock()
	switch {
	case rest == nil:
		f.abandon()
	case gone:
		rest.Close()
		f.abandon()
	}
	f.finish()
}

/*
read runs the query and reads it whole into f.res, unless it is too large to
keep: then it stops reading and hands back what it has read followed by the
rest, unread, for its own caller only.

ctx is the flight's, cancelled when everyone waiting on it has gone.
*/
func (x sharingExecutor) read(ctx context.Context, p query.Plan, f *flight) (Rows, *chained, error) {
	rows, err := x.inner.Execute(ctx, p)
	if err != nil {
		return nil, nil, err
	}
	cols, err := rows.Columns()
	if err != nil {
		rows.Close()
		return nil, nil, err
	}
	f.res.cols = cols
	size := 0
	for rows.Next() {
		row := make([]any, len(cols))
		into := make([]any, len(cols))
		for i := range row {
			into[i] = &row[i]
		}
		if err := rows.Scan(into...); err != nil {
			rows.Close()
			return nil, nil, err
		}
		f.res.rows = append(f.res.rows, row)
		size += weigh(row)
		if len(f.res.rows) > sharedRows || size > sharedLargest {
			return nil, &chained{head: replay{result: f.res}, tail: rows}, nil
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, nil, err
	}
	f.whole = true
	return &replay{result: f.res}, nil, nil
}

// weigh is roughly what a row costs to keep.
func weigh(row []any) int {
	n := 24 * len(row)
	for _, v := range row {
		switch v := v.(type) {
		case string:
			n += len(v)
		case []byte:
			n += len(v)
		}
	}
	return n
}

// keep stores a result, making room by dropping what has expired and then
// what expires soonest. Called with mu held.
func (c *shared) keep(key string, r result, every time.Duration) {
	now := time.Now()
	if old, ok := c.entries[key]; ok {
		c.bytes -= old.size
		delete(c.entries, key)
	}
	size := len(key) + 64
	for _, row := range r.rows {
		size += weigh(row)
	}
	for len(c.entries) >= sharedEntries || c.bytes+size > sharedBytes {
		var victim string
		var soonest time.Time
		for k, e := range c.entries {
			if !e.until.After(now) {
				victim = k
				break
			}
			if victim == "" || e.until.Before(soonest) {
				victim, soonest = k, e.until
			}
		}
		if victim == "" {
			break
		}
		c.bytes -= c.entries[victim].size
		delete(c.entries, victim)
	}
	c.entries[key] = &kept{result: r, until: now.Add(every), size: size}
	c.bytes += size
}

// replay reads a kept result as rows. Every reader here scans into *any.
type replay struct {
	result
	at int
}

func (r *replay) Columns() ([]string, error) { return r.cols, nil }
func (r *replay) Next() bool                 { r.at++; return r.at <= len(r.rows) }
func (r *replay) Err() error                 { return nil }
func (r *replay) Close() error               { return nil }

func (r *replay) Scan(dest ...any) error {
	row := r.rows[r.at-1]
	if len(dest) != len(row) {
		return fmt.Errorf("run: scan wants %d values, the row has %d", len(dest), len(row))
	}
	for i, d := range dest {
		p, ok := d.(*any)
		if !ok {
			return fmt.Errorf("run: a shared result scans into *any, not %T", d)
		}
		*p = row[i]
	}
	return nil
}

// chained is what was read, then the rest of the rows straight from the source.
type chained struct {
	head   replay
	tail   Rows
	done   func()
	onTail bool
}

func (c *chained) Columns() ([]string, error) { return c.head.cols, nil }

func (c *chained) Next() bool {
	if !c.onTail {
		if c.head.Next() {
			return true
		}
		c.onTail = true
	}
	return c.tail.Next()
}

func (c *chained) Scan(dest ...any) error {
	if c.onTail {
		return c.tail.Scan(dest...)
	}
	return c.head.Scan(dest...)
}

func (c *chained) Err() error { return c.tail.Err() }
func (c *chained) Close() error {
	err := c.tail.Close()
	if c.done != nil {
		c.done()
	}
	return err
}

/*
encode writes the view as JSON once, and names that JSON.

The tag is what lets a screen ask "has anything changed?" and be told no in a
few bytes: it sends the tag of what it has, and the same tag back means the
same figures, so nothing is sent and nothing redrawn.
*/
func (v *View) encode() {
	if v.body != nil {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	sum := sha256.Sum256(b)
	v.body, v.tag = b, fmt.Sprintf(`"%x"`, sum[:16])
}

// Encoded is the view as JSON and its tag, for a caller that writes it.
func (v View) Encoded() ([]byte, string) {
	v.encode()
	return v.body, v.tag
}
