// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for shared.go: screens share queries, never across row-level security.

package run_test

import (
	"context"
	"database/sql"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/query"
)

// counting is an executor that counts the statements reaching the database.
type counting struct {
	inner run.Executor
	n     atomic.Int64
}

func (c *counting) Execute(ctx context.Context, p query.Plan) (run.Rows, error) {
	c.n.Add(1)
	return c.inner.Execute(ctx, p)
}

func sharing(t *testing.T) (*run.Service, definition.Report, *counting, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:shared?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	ds, _ := yamlcodec.Loader{}.Dataset([]byte(datasetYAML))
	rep, _ := yamlcodec.Loader{}.Report([]byte(reportYAML))
	c := &counting{inner: sqldriver.NewExecutor(db)}
	s := run.New(datasets{"invoices": ds}, run.One{Only: run.Engine{
		Executor: c, Builder: query.NewBuilder(query.SQLite{}),
	}}).WithSharing()
	return s, rep, c, db
}

// Ten screens on one dashboard: the database sees one round of queries.
func TestScreensShowingTheSameThingShareOneQuery(t *testing.T) {
	s, rep, c, _ := sharing(t)
	first := render(t, s, rep, run.Request{}, customer("c-1"))
	once := c.n.Load()
	for range 9 {
		v := render(t, s, rep, run.Request{}, customer("c-1"))
		if v.Blocks[0].Value != first.Blocks[0].Value {
			t.Fatalf("a shared screen saw %q, the first %q", v.Blocks[0].Value, first.Blocks[0].Value)
		}
	}
	if c.n.Load() != once {
		t.Fatalf("10 screens ran %d statements, one would run %d", c.n.Load(), once)
	}
}

// Screens arriving together wait for one query rather than each starting one.
func TestScreensArrivingAtOnceWaitForOneQuery(t *testing.T) {
	s, rep, c, _ := sharing(t)
	_ = render(t, s, rep, run.Request{}, customer("c-9")) // how many statements one screen runs
	per := c.n.Load()
	c.n.Store(0)
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = s.Render(context.Background(), rep, run.Request{Params: map[string]any{"from": "2026-01-01"}}, customer("c-1"))
		}()
	}
	wg.Wait()
	if c.n.Load() > per {
		t.Fatalf("20 screens at once ran %d statements, one would run %d", c.n.Load(), per)
	}
}

// Row-level security is written into the statement, so two readers it tells
// apart never share, however their screens interleave.
func TestSharingNeverCrossesRowLevelSecurity(t *testing.T) {
	s, rep, _, _ := sharing(t)
	for range 3 {
		one := render(t, s, rep, run.Request{}, customer("c-1"))
		two := render(t, s, rep, run.Request{}, customer("c-2"))
		if one.Blocks[0].Value != "4,000" || two.Blocks[0].Value != "13,000" {
			t.Fatalf("c-1 saw %q, c-2 saw %q", one.Blocks[0].Value, two.Blocks[0].Value)
		}
	}
}

// After the report's interval the next screen reads the source again, and a
// change there reaches it — and changes the view's tag, which is how a screen
// knows to redraw.
func TestAfterTheIntervalAChangeReachesTheScreen(t *testing.T) {
	s, rep, c, db := sharing(t)
	rep.Live = definition.Duration(40 * time.Millisecond)
	before := render(t, s, rep, run.Request{}, customer("c-1"))
	_, tagBefore := before.Encoded()
	again := render(t, s, rep, run.Request{}, customer("c-1"))
	if _, tag := again.Encoded(); tag != tagBefore {
		t.Fatal("the same figures were given a different tag")
	}
	if _, err := db.Exec(`UPDATE invoices SET total = total + 1000 WHERE id = 'i1'`); err != nil {
		t.Fatal(err)
	}
	n := c.n.Load()
	time.Sleep(60 * time.Millisecond)
	after := render(t, s, rep, run.Request{}, customer("c-1"))
	if c.n.Load() == n {
		t.Fatal("the interval passed and nothing was read again")
	}
	if after.Blocks[0].Value != "5,000" {
		t.Fatalf("after the change the stat is %q, want 5,000", after.Blocks[0].Value)
	}
	if _, tag := after.Encoded(); tag == tagBefore {
		t.Fatal("changed figures kept the old tag")
	}
}

// A company where each person sees their own sales and those of everyone
// below them: the row-level security rule matches a position's path in the
// org chart and every path beneath it.
const orgSchema = `
CREATE TABLE sales (id TEXT, seller_path TEXT, issued_at TEXT, total REAL);
INSERT INTO sales VALUES
  ('s1','/ceo/','2026-07-01',    1),
  ('s2','/ceo/east/','2026-07-02', 10),
  ('s3','/ceo/east/rep-a/','2026-07-03', 100),
  ('s4','/ceo/east/rep-b/','2026-07-04', 1000),
  ('s5','/ceo/west/','2026-07-05', 10000),
  ('s6','/ceo/west/rep-c/','2026-07-06', 100000);`

const orgDatasetYAML = `
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: invoices}
spec:
  sources: [{ref: warehouse}]
  query: |
    SELECT id, seller_path, issued_at, total FROM sales
    WHERE issued_at >= {{ .params.from }}
  params:
    - {name: from, type: date, required: true}
  fields:
    - {name: id,          type: string,  role: dimension, hidden: true}
    - {name: seller_path, type: string,  role: dimension, hidden: true}
    - {name: issued_at,   type: date,    role: dimension, label: Issued}
    - {name: total, type: decimal, role: measure, aggregate: sum, label: Amount}
  rowLevelSecurity:
    - predicate: seller_path LIKE {{ .scope.position_path }} || '%'`

const orgReportYAML = `
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: team-sales}
spec:
  dataset: invoices
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: stat
          label: Team sales
          value: {field: total, aggregate: sum}`

func position(subject, path string) principal.Principal {
	return principal.Principal{Subject: subject, OrgID: "o1", ProjectID: "p1",
		ProjectRole: principal.ProjectViewer, Scope: map[string]string{"position_path": path}}
}

// Two managers each see their own team, never the other's, however their
// screens interleave; the head of the company sees both teams; and two people
// in the same position, on two screens, share the one query.
func TestManagersSeeTheirSubordinatesAndNeverEachOther(t *testing.T) {
	db, err := sql.Open("sqlite", "file:org?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(orgSchema); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(orgDatasetYAML))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(orgReportYAML))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	c := &counting{inner: sqldriver.NewExecutor(db)}
	s := run.New(datasets{"invoices": ds}, run.One{Only: run.Engine{
		Executor: c, Builder: query.NewBuilder(query.SQLite{}),
	}}).WithSharing()

	want := map[string]string{"/ceo/east/": "1,110", "/ceo/west/": "110,000", "/ceo/": "111,111"}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var wrong []string
	for i := range 30 {
		for path, total := range want {
			wg.Go(func() {
				v, err := s.Render(context.Background(), rep,
					run.Request{Params: map[string]any{"from": "2026-01-01"}},
					position("u"+string(rune('a'+i%3)), path))
				got := ""
				if err != nil {
					got = err.Error()
				} else {
					got = v.Blocks[0].Value
				}
				if got != total {
					mu.Lock()
					wrong = append(wrong, path+" saw "+got+", want "+total)
					mu.Unlock()
				}
			})
		}
	}
	wg.Wait()
	if len(wrong) > 0 {
		t.Fatalf("%d screens saw someone else's figures, first: %s", len(wrong), wrong[0])
	}

	// Ninety screens, three positions: each position's queries ran once.
	n := c.n.Load()
	single := &counting{inner: sqldriver.NewExecutor(db)}
	alone := run.New(datasets{"invoices": ds}, run.One{Only: run.Engine{
		Executor: single, Builder: query.NewBuilder(query.SQLite{}),
	}})
	render(t, alone, rep, run.Request{}, position("solo", "/ceo/east/"))
	if per := single.n.Load(); n != 3*per {
		t.Fatalf("90 screens over 3 positions ran %d queries, want %d", n, 3*per)
	}
}

// stalling holds every query until released, and records each one the
// database would have been told to stop.
type stalling struct {
	inner     run.Executor
	release   chan struct{}
	started   chan struct{}
	cancelled atomic.Int64
}

func (s *stalling) Execute(ctx context.Context, p query.Plan) (run.Rows, error) {
	s.started <- struct{}{}
	select {
	case <-s.release:
		return s.inner.Execute(ctx, p)
	case <-ctx.Done():
		s.cancelled.Add(1)
		return nil, ctx.Err()
	}
}

// A shared query keeps running while anyone still waits on it, and is
// cancelled on the database once the last screen has hung up — as an unshared
// one would be, rather than left running for nobody.
func TestASharedQueryStopsWhenEveryScreenHasHungUp(t *testing.T) {
	db, err := sql.Open("sqlite", "file:hangup?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	ds, _ := yamlcodec.Loader{}.Dataset([]byte(datasetYAML))
	rep, _ := yamlcodec.Loader{}.Report([]byte(orgReportYAML))
	st := &stalling{inner: sqldriver.NewExecutor(db), release: make(chan struct{}), started: make(chan struct{}, 16)}
	s := run.New(datasets{"invoices": ds}, run.One{Only: run.Engine{
		Executor: st, Builder: query.NewBuilder(query.SQLite{}),
	}}).WithSharing()

	screen := func() (context.CancelFunc, <-chan error) {
		ctx, hangUp := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() {
			_, err := s.Render(ctx, rep, run.Request{Params: map[string]any{"from": "2026-01-01"}}, customer("c-1"))
			done <- err
		}()
		return hangUp, done
	}

	first, firstDone := screen()
	<-st.started
	second, secondDone := screen()
	// The second is waiting on the first's query.
	for joined := time.Now().Add(5 * time.Second); s.Waiting() < 2; {
		if time.Now().After(joined) {
			t.Fatal("the second screen never joined the first's query")
		}
		time.Sleep(time.Millisecond)
	}

	first()
	if err := <-firstDone; err == nil {
		t.Fatal("a screen that hung up got an answer")
	}
	time.Sleep(50 * time.Millisecond)
	if st.cancelled.Load() != 0 {
		t.Fatal("the query was cancelled while another screen still waited on it")
	}

	second()
	<-secondDone
	deadline := time.Now().Add(5 * time.Second)
	for st.cancelled.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := st.cancelled.Load(); n != 1 {
		t.Fatalf("every screen hung up and %d queries were cancelled on the database, want 1", n)
	}
}
