// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a made fix is kept with its baseline, inside its organization.

package sql_test

import (
	"context"
	"testing"
	"time"

	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/workload"
)

func TestAppliedOnSQLite(t *testing.T)   { appliedFixesStayInTheirOrg(t, open(t)) }
func TestAppliedOnPostgres(t *testing.T) { appliedFixesStayInTheirOrg(t, postgres(t)) }

func appliedFixesStayInTheirOrg(t *testing.T, s *sqlstore.Store) {
	ctx := context.Background()
	at := time.Date(2026, 12, 6, 10, 10, 0, 0, time.UTC)
	base := map[string]workload.Rollup{"finance/pg/f": {Runs: 20, TotalMS: 40000}}
	fix := advice.Applied{Org: "acme", ID: "r1", Kind: advice.Index, SQL: "CREATE INDEX …", How: advice.ByCronos,
		Status: advice.Running, At: at, Baseline: base}
	for _, a := range []advice.Applied{fix, {Org: "globex", ID: "r1", At: at, Status: advice.Done}} {
		if err := s.SaveApplied(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	fix.Status = advice.Done
	if err := s.SaveApplied(ctx, fix); err != nil {
		t.Fatal(err)
	}
	got, err := s.Applied(ctx, "acme", at.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Org != "acme" || got[0].Status != advice.Done || got[0].Baseline["finance/pg/f"].Runs != 20 {
		t.Fatalf("want acme's fix, replaced, with its baseline: %+v", got)
	}
	if n, _ := s.PruneApplied(ctx, at.Add(time.Minute)); n != 2 {
		t.Fatalf("pruned %d", n)
	}
}
