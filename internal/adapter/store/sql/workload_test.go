// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that query rollups add up, stay inside their organization and are pruned.

package sql_test

import (
	"context"
	"testing"
	"time"

	store "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/core/workload"
)

var hour = time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)

func rollup(org, project string, runs int64, maxMS float64) workload.Rollup {
	r := workload.Rollup{Key: workload.Key{Org: org, Project: project, Source: "pg",
		Fingerprint: "abc", Report: "sales", Block: "Revenue", Origin: workload.Portal, Hour: hour},
		Runs: runs, Rows: runs * 10, TotalMS: float64(runs) * 100, MaxMS: maxMS}
	r.Buckets[4] = runs
	return r
}

func statement(org, project string) workload.Statement {
	return workload.Statement{Org: org, Project: project, Source: "pg", Driver: "postgres",
		Fingerprint: "abc", SQL: "select ? from orders", FirstSeen: hour, LastSeen: hour}
}

func TestWorkloadOnSQLite(t *testing.T)   { workloadAddsUpAndStaysInItsOrg(t, open(t)) }
func TestWorkloadOnPostgres(t *testing.T) { workloadAddsUpAndStaysInItsOrg(t, postgres(t)) }

func workloadAddsUpAndStaysInItsOrg(t *testing.T, s *store.Store) {
	ctx := context.Background()
	for _, flush := range []workload.Rollup{rollup("acme", "finance", 3, 80), rollup("acme", "finance", 2, 95)} {
		if err := s.SaveWorkload(ctx, []workload.Rollup{flush},
			[]workload.Statement{statement("acme", "finance")}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SaveWorkload(ctx, []workload.Rollup{rollup("globex", "finance", 7, 10)},
		[]workload.Statement{statement("globex", "finance")}); err != nil {
		t.Fatal(err)
	}

	got, err := s.Rollups(ctx, "acme", nil, hour.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Runs != 5 || got[0].Rows != 50 || got[0].MaxMS != 95 || got[0].Buckets[4] != 5 {
		t.Fatalf("two flushes of one hour did not add up: %+v", got)
	}
	sts, _ := s.Statements(ctx, "acme", nil)
	if len(sts) != 1 || sts[0].Org != "acme" || sts[0].SQL != "select ? from orders" {
		t.Fatalf("statements: %+v", sts)
	}

	for _, projects := range [][]string{{"sales"}, {}} {
		if rs, _ := s.Rollups(ctx, "acme", projects, time.Time{}); len(rs) != 0 {
			t.Fatalf("projects %v read %d rollups of another project", projects, len(rs))
		}
	}
	if rs, _ := s.Rollups(ctx, "initech", nil, time.Time{}); len(rs) != 0 {
		t.Fatalf("an organization with no queries read %d rows of another's", len(rs))
	}

	n, err := s.PruneWorkload(ctx, hour.Add(time.Hour))
	if err != nil || n != 2 {
		t.Fatalf("pruned %d, %v; want both organizations' hour", n, err)
	}
	if sts, _ := s.Statements(ctx, "acme", nil); len(sts) != 0 {
		t.Fatal("a statement no rollup names was kept")
	}
}
