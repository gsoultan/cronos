// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Recorder rolls samples up by the hour in memory and flushes them to the store.

package workload

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// MaxKeys bounds how many rollups are held between flushes. Each is a few
// hundred bytes; at the bound a flush is due anyway, and past it a sample is
// counted as dropped rather than grown into.
const MaxKeys = 20000

// Retain is how long rollups are kept: four weeks and a few days, so "the same
// day last month" is still there to compare with.
const Retain = 32 * 24 * time.Hour

/*
Recorder rolls samples up by the hour and flushes them to the store.

In memory between flushes, because the alternative is a write to the store for
every query a report runs, and the store is the same database that answers
sign-ins. A minute of rollups lost to a crash is the price, and it is the
cheapest thing this feature could lose.
*/
type Recorder struct {
	mu         sync.Mutex
	rollups    map[workload.Key]*workload.Rollup
	statements map[string]workload.Statement
	dropped    atomic.Int64

	store Store
	log   *slog.Logger
	now   func() time.Time

	// inspections reads the plans of slow statements, when attached.
	inspections *Inspections
}

// NewRecorder records into store.
func NewRecorder(store Store, log *slog.Logger) *Recorder {
	return &Recorder{
		rollups:    map[workload.Key]*workload.Rollup{},
		statements: map[string]workload.Statement{},
		store:      store, log: log, now: time.Now,
	}
}

// Record counts one sample. Safe for concurrent use; never blocks on the store.
func (r *Recorder) Record(s workload.Sample) {
	k := workload.KeyOf(s)
	r.mu.Lock()
	defer r.mu.Unlock()
	roll, ok := r.rollups[k]
	if !ok {
		if len(r.rollups) >= MaxKeys {
			r.dropped.Add(1)
			return
		}
		roll = &workload.Rollup{Key: k}
		r.rollups[k] = roll
	}
	roll.Add(s)
	r.remember(k, s)
}

func (r *Recorder) remember(k workload.Key, s workload.Sample) {
	id := k.Org + "\x00" + workload.StatementID(k.Project, k.Source, k.Fingerprint)
	st, ok := r.statements[id]
	if !ok {
		st = workload.Statement{
			Org: k.Org, Project: k.Project, Source: k.Source, Driver: s.Driver,
			Fingerprint: k.Fingerprint, SQL: s.Statement, FirstSeen: s.Started,
		}
	}
	st.LastSeen = s.Started
	r.statements[id] = st
}

// Inspect attaches inspections: every query recorded is offered to it, and
// the slow ones have their plans read. Call before the recorder is in use.
func (r *Recorder) Inspect(i *Inspections) { r.inspections = i }

// Offer passes a recorded query on to the attached inspections, if any.
func (r *Recorder) Offer(s workload.Sample, p query.Plan, in Inspector) {
	if r.inspections != nil {
		r.inspections.Offer(s, p, in)
	}
}

// Again has a statement's plan read on its next run; see Inspections.Again.
func (r *Recorder) Again(org, project, source, fingerprint string) {
	if r.inspections != nil {
		r.inspections.Again(org, project, source, fingerprint)
	}
}

// Dropped is how many samples arrived while the buffer was full.
func (r *Recorder) Dropped() int64 { return r.dropped.Load() }

// Flush writes what has been recorded since the last flush. On failure the
// rollups are put back, bounded as ever, for the next one to try.
func (r *Recorder) Flush(ctx context.Context) error {
	r.mu.Lock()
	rollups, statements := r.rollups, r.statements
	r.rollups = map[workload.Key]*workload.Rollup{}
	r.statements = map[string]workload.Statement{}
	r.mu.Unlock()
	if len(rollups) == 0 {
		return nil
	}
	rs := make([]workload.Rollup, 0, len(rollups))
	for _, v := range rollups {
		rs = append(rs, *v)
	}
	ss := make([]workload.Statement, 0, len(statements))
	for _, v := range statements {
		ss = append(ss, v)
	}
	if err := r.store.SaveWorkload(ctx, rs, ss); err != nil {
		r.restore(rs, ss)
		return err
	}
	return nil
}

func (r *Recorder) restore(rs []workload.Rollup, ss []workload.Statement) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, roll := range rs {
		if cur, ok := r.rollups[roll.Key]; ok {
			cur.Merge(roll)
			continue
		}
		if len(r.rollups) >= MaxKeys {
			r.dropped.Add(roll.Runs)
			continue
		}
		c := roll
		r.rollups[roll.Key] = &c
	}
	for _, st := range ss {
		id := st.Org + "\x00" + workload.StatementID(st.Project, st.Source, st.Fingerprint)
		if _, ok := r.statements[id]; !ok {
			r.statements[id] = st
		}
	}
}
