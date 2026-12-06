// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that slow statements have their plans read, once, and keep no values.

package workload_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// planner is an executor that can read plans. It answers with a condition
// that still holds the argument it was given, as a database's EXPLAIN does.
type planner struct {
	fakeExec
	mu    sync.Mutex
	asked int
	fail  error
}

func (p *planner) Inspect(_ context.Context, pl query.Plan) (workload.Inspection, error) {
	p.mu.Lock()
	p.asked++
	p.mu.Unlock()
	if p.fail != nil {
		return workload.Inspection{}, p.fail
	}
	return workload.Inspection{Nodes: []workload.Node{{Op: "Seq Scan", Table: "orders", Full: true,
		Condition: workload.Normalize("region = 'EMEA'")}}}, nil
}

func slowSample(took time.Duration) workload.Sample {
	return workload.Sample{Org: "acme", Project: "finance", Source: "warehouse", Driver: "postgres",
		Statement: workload.Normalize(plan().SQL()), Took: took}
}

func running(t *testing.T, store *memStore, slow time.Duration) *appwl.Inspections {
	t.Helper()
	ins := appwl.NewInspections(store, slow, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go ins.Run(ctx)
	return ins
}

func waitSaved(t *testing.T, store *memStore, n int) []workload.Inspection {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if got := store.saved(); len(got) >= n {
			return got
		}
	}
	t.Fatalf("want %d plans saved, got %d", n, len(store.saved()))
	return nil
}

func TestASlowStatementHasItsPlanReadOnce(t *testing.T) {
	store, p := &memStore{}, &planner{}
	ins := running(t, store, 500*time.Millisecond)
	ins.Offer(slowSample(2*time.Second), plan(), p)
	ins.Offer(slowSample(3*time.Second), plan(), p)
	got := waitSaved(t, store, 1)
	time.Sleep(20 * time.Millisecond)
	if p.asked != 1 || len(store.saved()) != 1 {
		t.Fatalf("one statement should be planned once in %v, asked %d", appwl.InspectEvery, p.asked)
	}
	in := got[0]
	if in.Org != "acme" || in.Project != "finance" || in.Source != "warehouse" || in.TookMS != 2000 ||
		in.Fingerprint != workload.Fingerprint(slowSample(0).Statement) || in.ReadAt.IsZero() {
		t.Fatalf("inspection not keyed to its statement: %+v", in)
	}
	if strings.Contains(in.Nodes[0].Condition, "EMEA") {
		t.Fatalf("a value was kept: %q", in.Nodes[0].Condition)
	}
}

func TestOnlySlowTimedOutOrCappedQueriesAreInspected(t *testing.T) {
	store, p := &memStore{}, &planner{}
	ins := running(t, store, time.Second)
	fast := slowSample(10 * time.Millisecond)
	broken := slowSample(5 * time.Second)
	broken.Failed = true
	ins.Offer(fast, plan(), p)
	ins.Offer(broken, plan(), p)
	time.Sleep(30 * time.Millisecond)
	if p.asked != 0 {
		t.Fatalf("a fast or failed query was inspected")
	}
	timedOut := slowSample(10 * time.Millisecond)
	timedOut.Failed, timedOut.TimedOut, timedOut.Source = true, true, "a"
	capped := slowSample(10 * time.Millisecond)
	capped.Capped, capped.Source = true, "b"
	ins.Offer(timedOut, plan(), p)
	ins.Offer(capped, plan(), p)
	waitSaved(t, store, 2)
}

func TestInspectionOffIsOff(t *testing.T) {
	store, p := &memStore{}, &planner{}
	ins := running(t, store, 0)
	ins.Offer(slowSample(time.Minute), plan(), p)
	time.Sleep(30 * time.Millisecond)
	if p.asked != 0 {
		t.Fatal("a zero threshold should turn inspection off")
	}
}

func TestARefusedPlanIsKeptWithoutItsValues(t *testing.T) {
	store := &memStore{}
	p := &planner{fail: errors.New(`invalid input syntax for type integer: "ACME-secret-42"`)}
	running(t, store, time.Millisecond).Offer(slowSample(time.Second), plan(), p)
	got := waitSaved(t, store, 1)[0]
	if got.Error == "" || strings.Contains(got.Error, "ACME-secret") || strings.Contains(got.Error, "42") {
		t.Fatalf("error kept as %q", got.Error)
	}
}

func TestAFullQueueDropsRatherThanBlocks(t *testing.T) {
	store, p := &memStore{}, &planner{}
	ins := appwl.NewInspections(store, time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for i := 0; i < appwl.Queue+5; i++ {
		s := slowSample(time.Second)
		s.Source = strings.Repeat("s", i+1)
		ins.Offer(s, plan(), p)
	}
	if ins.Dropped() != 5 {
		t.Fatalf("dropped %d, want 5", ins.Dropped())
	}
}

// watching is a sink that is also offered what it records.
type watching struct {
	sink
	offered int
}

func (w *watching) Offer(workload.Sample, query.Plan, appwl.Inspector) { w.offered++ }

func TestTimedOffersEachQueryWhenItsPlanCanBeRead(t *testing.T) {
	w := &watching{}
	ex := appwl.Wrap(&planner{fakeExec: fakeExec{rows: 3}}, w, here, "warehouse", "postgres")
	rows, err := ex.Execute(context.Background(), plan())
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
	}
	rows.Close()
	if w.offered != 1 || len(w.in) != 1 {
		t.Fatalf("offered %d, recorded %d", w.offered, len(w.in))
	}
	plain := appwl.Wrap(fakeExec{rows: 1}, w, here, "warehouse", "duckdb")
	rows, _ = plain.Execute(context.Background(), plan())
	rows.Close()
	if w.offered != 1 {
		t.Fatal("an executor that cannot read plans was offered")
	}
}
