// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a statement keeps its latest plan, inside its organization.

package sql_test

import (
	"context"
	"testing"
	"time"

	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/core/workload"
)

func TestPlansOnSQLite(t *testing.T)   { plansAreReplacedAndStayInTheirOrg(t, open(t)) }
func TestPlansOnPostgres(t *testing.T) { plansAreReplacedAndStayInTheirOrg(t, postgres(t)) }

func plansAreReplacedAndStayInTheirOrg(t *testing.T, s *sqlstore.Store) {
	ctx := context.Background()
	at := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	in := func(org, project string, read time.Time, op string) workload.Inspection {
		return workload.Inspection{Org: org, Project: project, Source: "warehouse", Driver: "postgres",
			Fingerprint: "abc", ReadAt: read, TookMS: 1500,
			Nodes:  []workload.Node{{Op: op, Table: "orders", Full: true, Columns: []string{"region"}}},
			Tables: []workload.Table{{Name: "orders", Rows: 300000}}}
	}
	for _, x := range []workload.Inspection{
		in("acme", "finance", at, "Seq Scan"),
		in("acme", "finance", at.Add(time.Hour), "Index Scan"),
		in("acme", "sales", at, "Seq Scan"),
		in("globex", "finance", at, "Seq Scan"),
	} {
		if err := s.SavePlan(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	all, err := s.Plans(ctx, "acme", nil, "abc")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || all[0].Project != "finance" || all[0].Nodes[0].Op != "Index Scan" ||
		all[0].Org != "acme" || all[0].Tables[0].Rows != 300000 {
		t.Fatalf("want the latest plan per statement, newest first: %+v", all)
	}
	if every, _ := s.OrgPlans(ctx, "acme", nil); len(every) != 2 || every[0].Org != "acme" {
		t.Fatalf("an organization's plans: %+v", every)
	}
	sales, _ := s.Plans(ctx, "acme", []string{"sales"}, "abc")
	none, _ := s.Plans(ctx, "acme", []string{}, "abc")
	if len(sales) != 1 || sales[0].Project != "sales" || len(none) != 0 {
		t.Fatalf("project scope: %+v / %+v", sales, none)
	}
	n, err := s.PrunePlans(ctx, at.Add(30*time.Minute))
	if err != nil || n != 2 {
		t.Fatalf("pruned %d, %v", n, err)
	}
	if left, _ := s.Plans(ctx, "globex", nil, "abc"); len(left) != 0 {
		t.Fatalf("globex's old plan survived the prune: %+v", left)
	}
}
