// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a made fix is measured only by the runs after it, and that a
// reader sees only their own projects' part of it.

package advice_test

import (
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/workload"
)

func TestAFixRunsAsTheStatementsTheDatabaseTakes(t *testing.T) {
	f := advice.Fix{SQL: "-- builds without locking\nALTER TABLE t ADD INDEX i sku TYPE bloom_filter GRANULARITY 4;\nALTER TABLE t MATERIALIZE INDEX i;", Online: true}
	got := f.Statements()
	if len(got) != 2 || got[0] != "ALTER TABLE t ADD INDEX i sku TYPE bloom_filter GRANULARITY 4" || got[1] != "ALTER TABLE t MATERIALIZE INDEX i" {
		t.Fatalf("%q", got)
	}
	if !f.Runnable() || (advice.Fix{SQL: "x", Online: true, Script: true}).Runnable() || (advice.Fix{SQL: "x"}).Runnable() {
		t.Fatal("only an online, single-step fix is runnable")
	}
}

func rollup(project string, hour time.Time, runs int64, took time.Duration) workload.Rollup {
	r := workload.Rollup{Key: workload.Key{Org: "acme", Project: project, Source: "pg", Fingerprint: "f", Hour: hour}}
	for range runs {
		r.Add(workload.Sample{Took: took})
	}
	return r
}

func TestAFixIsMeasuredByTheRunsAfterIt(t *testing.T) {
	hour := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	before := rollup("finance", hour, 20, 2*time.Second)
	rec := advice.Recommendation{ID: "r", Kind: advice.Index, Fix: advice.Fix{SQL: "CREATE INDEX …"},
		Projects: []advice.Share{
			{Project: "finance", Source: "pg", Statements: []string{"f"}, Saving: advice.Saving{RunsPerWeek: 700, P95MS: 2000}},
			{Project: "sales", Source: "pg", Statements: []string{"f"}, Saving: advice.Saving{RunsPerWeek: 300, P95MS: 1500}},
		}}
	a := advice.Made(rec, advice.ByHand, "ada", hour.Add(10*time.Minute),
		map[string]workload.Rollup{workload.StatementID("finance", "pg", "f"): before})
	// The same hour, read again after the fix: the 20 slow runs and 10 fast ones.
	now := before
	now.Merge(rollup("finance", hour, 10, 20*time.Millisecond))
	later := rollup("finance", hour.Add(time.Hour), 30, 25*time.Millisecond)
	old := rollup("finance", hour.Add(-time.Hour), 50, 3*time.Second)
	mine := advice.AppliedWithin([]advice.Applied{a}, []string{"finance"})
	if len(mine) != 1 || mine[0].Others != 1 || len(mine[0].Projects) != 1 {
		t.Fatalf("finance's view: %+v", mine)
	}
	m := mine[0]
	m.Measured([]workload.Rollup{old, now, later, rollup("sales", hour, 5, time.Second)})
	if m.After == nil || m.After.Runs != 40 || m.After.P95MS > 50 {
		t.Fatalf("after should be the 40 fast runs: %+v", m.After)
	}
	if m.Before.RunsPerWeek != 700 || m.Before.P95MS != 2000 {
		t.Fatalf("before should be finance's alone: %+v", m.Before)
	}
	if len(advice.AppliedWithin([]advice.Applied{a}, []string{"portal"})) != 0 {
		t.Fatal("a project the fix was not for sees it")
	}
}
