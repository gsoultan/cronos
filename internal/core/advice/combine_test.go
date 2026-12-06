// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that one change to one database is one recommendation across projects,
// and that a reader sees only their own projects' part of it.

package advice_test

import (
	"testing"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/workload"
)

func TestOneDatabaseSharedByProjectsGetsOneFix(t *testing.T) {
	var qs []workload.Query
	var ps []workload.Inspection
	for _, project := range []string{"finance", "sales", "portal"} {
		q := query(project+"-q", "postgres", "SELECT sum(amount) FROM orders WHERE sku = 'X'")
		q.Project, q.Source, q.Reports = project, project+"-pg", []string{project + "-report"}
		qs = append(qs, q)
		ps = append(ps, plan(q, orders(300000), scan("orders", 15, "sku = ?")))
	}
	locate := func(project, source string) string {
		if project == "portal" {
			return "postgres other.host:5432/warehouse"
		}
		return "postgres db.acme:5432/warehouse"
	}
	all := advice.Combine(audit(qs, ps...), locate)
	var shared advice.Recommendation
	n := 0
	for _, r := range all {
		if r.Kind == advice.Index {
			n++
			if r.Database == "postgres db.acme:5432/warehouse" {
				shared = r
			}
		}
	}
	if n != 2 || len(shared.Projects) != 2 || shared.Saving.RunsPerWeek != 1400 || len(shared.Reports) != 2 {
		t.Fatalf("want finance and sales combined, portal apart: %d, %+v", n, shared)
	}
	mine := advice.Within(all, []string{"finance"})
	if len(mine) == 0 {
		t.Fatal("finance sees nothing")
	}
	for _, r := range mine {
		for _, s := range r.Projects {
			if s.Project != "finance" {
				t.Fatalf("finance sees %s's share", s.Project)
			}
		}
		for _, rep := range r.Reports {
			if rep != "finance-report" {
				t.Fatalf("finance sees report %s", rep)
			}
		}
		if r.Kind == advice.Index && (r.OtherProjects != 1 || r.Saving.RunsPerWeek != 700) {
			t.Fatalf("finance's index: %+v", r)
		}
	}
	if len(advice.Within(all, []string{"nobody"})) != 0 {
		t.Fatal("a project with no statements sees advice")
	}
}
