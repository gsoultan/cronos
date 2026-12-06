// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Fakes the workload tests share: an executor, its rows, a sink and a store.

package workload_test

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

type fakeRows struct {
	n, i int
	err  error
}

func (r *fakeRows) Columns() ([]string, error) { return []string{"a"}, nil }
func (r *fakeRows) Next() bool                 { r.i++; return r.i <= r.n }
func (r *fakeRows) Scan(dest ...any) error     { return nil }
func (r *fakeRows) Err() error                 { return r.err }
func (r *fakeRows) Close() error               { return nil }

type fakeExec struct {
	rows int
	err  error
	rerr error
}

func (e fakeExec) Execute(context.Context, query.Plan) (run.Rows, error) {
	if e.err != nil {
		return nil, e.err
	}
	return &fakeRows{n: e.rows, err: e.rerr}, nil
}

type verifyingExec struct{ fakeExec }

func (verifyingExec) Verify(context.Context, query.Plan) error { return errors.New("verified") }

type sink struct {
	mu sync.Mutex
	in []workload.Sample
}

func (s *sink) Record(x workload.Sample) { s.mu.Lock(); s.in = append(s.in, x); s.mu.Unlock() }

func plan() query.Plan {
	ds := definition.Dataset{Name: "orders",
		Query: "SELECT region, amount FROM orders WHERE region = 'EMEA'"}
	p, err := query.NewBuilder(query.Postgres{}).Build(ds, nil,
		principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin, Member: true})
	if err != nil {
		panic(err)
	}
	return p
}

func here() (string, string) { return "acme", "finance" }

type memStore struct {
	mu         sync.Mutex
	rollups    []workload.Rollup
	statements []workload.Statement
	plans      []workload.Inspection
	applied    []advice.Applied
	fail       bool
}

func (m *memStore) SavePlan(_ context.Context, in workload.Inspection) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.plans = append(m.plans, in)
	return nil
}

func (m *memStore) Plans(_ context.Context, org string, projects []string, fp string) ([]workload.Inspection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []workload.Inspection
	for _, p := range m.plans {
		if p.Org == org && in(projects, p.Project) && p.Fingerprint == fp {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *memStore) OrgPlans(_ context.Context, org string, projects []string) ([]workload.Inspection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []workload.Inspection
	for _, p := range m.plans {
		if p.Org == org && in(projects, p.Project) {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *memStore) saved() []workload.Inspection {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]workload.Inspection(nil), m.plans...)
}

func (m *memStore) PrunePlans(context.Context, time.Time) (int64, error) { return 0, nil }

func (m *memStore) SaveWorkload(_ context.Context, rs []workload.Rollup, ss []workload.Statement) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return errors.New("store down")
	}
	m.rollups = append(m.rollups, rs...)
	m.statements = append(m.statements, ss...)
	return nil
}

func (m *memStore) Rollups(_ context.Context, org string, projects []string, since time.Time) ([]workload.Rollup, error) {
	var out []workload.Rollup
	for _, r := range m.rollups {
		if r.Org == org && in(projects, r.Project) && !r.Hour.Before(since) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *memStore) Statements(_ context.Context, org string, projects []string) ([]workload.Statement, error) {
	var out []workload.Statement
	for _, s := range m.statements {
		if s.Org == org && in(projects, s.Project) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (m *memStore) PruneWorkload(context.Context, time.Time) (int64, error) { return 0, nil }

func in(set []string, v string) bool {
	if set == nil {
		return true
	}
	for _, s := range set {
		if s == v {
			return true
		}
	}
	return false
}

func (m *memStore) SaveApplied(_ context.Context, a advice.Applied) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, x := range m.applied {
		if x.Org == a.Org && x.ID == a.ID {
			m.applied[i] = a
			return nil
		}
	}
	m.applied = append(m.applied, a)
	return nil
}

func (m *memStore) Applied(_ context.Context, org string, since time.Time) ([]advice.Applied, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []advice.Applied
	for _, a := range m.applied {
		if a.Org == org && !a.At.Before(since) {
			out = append(out, a)
		}
	}
	return out, nil
}

func (m *memStore) PruneApplied(context.Context, time.Time) (int64, error) { return 0, nil }
