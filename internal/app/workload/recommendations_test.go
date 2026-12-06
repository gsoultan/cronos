// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that recommendations are built only from what the caller may read.

package workload_test

import (
	"context"
	"errors"
	"testing"
	"time"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// slowScans is a store where two projects of acme each run one slow
// statement that scans a large table on a selective filter.
func slowScans() *memStore {
	m := &memStore{}
	hour := time.Now().UTC().Truncate(time.Hour)
	stmt := workload.Normalize("SELECT sum(amount) FROM orders WHERE sku = 'X'")
	fp := workload.Fingerprint(stmt)
	for _, project := range []string{"finance", "sales"} {
		r := workload.Rollup{Key: workload.Key{Org: "acme", Project: project, Source: "pg", Fingerprint: fp,
			Report: project + "-report", Origin: workload.Portal, Hour: hour}, Runs: 500, TotalMS: 500 * 1500, MaxMS: 3000}
		r.Buckets[workload.Bucket(1500*time.Millisecond)] = 500
		m.rollups = append(m.rollups, r)
		m.statements = append(m.statements, workload.Statement{Org: "acme", Project: project, Source: "pg",
			Driver: "postgres", Fingerprint: fp, SQL: stmt})
		m.plans = append(m.plans, workload.Inspection{Org: "acme", Project: project, Source: "pg", Driver: "postgres",
			Fingerprint: fp, Nodes: []workload.Node{{Op: "Seq Scan", Table: "orders", Full: true, Rows: 10}},
			Tables: []workload.Table{{Name: "orders", Rows: 400000, Analyzed: &hour}}})
	}
	return m
}

func TestRecommendationsComeOnlyFromProjectsTheCallerMayRead(t *testing.T) {
	svc := appwl.NewService(slowScans())
	ctx := context.Background()
	owner, _ := svc.Recommendations(ctx, principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner}, 7, "")
	if len(owner) != 2 {
		t.Fatalf("the owner should see an index for each project: %+v", owner)
	}
	admin, _ := svc.Recommendations(ctx, principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, 7, "")
	if len(admin) != 1 || admin[0].Project != "finance" || admin[0].Reports[0] != "finance-report" {
		t.Fatalf("a project admin reads their project's only: %+v", admin)
	}
	other, _ := svc.Recommendations(ctx, principal.Principal{OrgID: "globex", OrgRole: principal.OrgOwner}, 7, "")
	if len(other) != 0 {
		t.Fatalf("another organization read acme's advice: %+v", other)
	}
	_, err := svc.Recommendations(ctx, principal.Principal{OrgID: "acme", Platform: true}, 7, "")
	if !errors.Is(err, appwl.ErrNotAllowed) {
		t.Fatalf("a platform admin who is not a member: %v", err)
	}
}

type oneDatabase struct{}

func (oneDatabase) Locate(org, project, source string) string {
	return "postgres db.acme:5432/warehouse"
}

func TestProjectsReadingOneDatabaseShareOneRecommendation(t *testing.T) {
	svc := appwl.NewService(slowScans()).Locating(oneDatabase{})
	ctx := context.Background()
	owner, _ := svc.Recommendations(ctx, principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner}, 7, "")
	if len(owner) != 1 || len(owner[0].Projects) != 2 || owner[0].Saving.RunsPerWeek != 1000 {
		t.Fatalf("the owner should see one index for both projects: %+v", owner)
	}
	admin, _ := svc.Recommendations(ctx, principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, 7, "")
	if len(admin) != 1 || len(admin[0].Projects) != 1 || admin[0].OtherProjects != 1 ||
		admin[0].Saving.RunsPerWeek != 500 || len(admin[0].Reports) != 1 || len(admin[0].Statements) != 1 {
		t.Fatalf("a project admin sees their share and a count of the rest: %+v", admin)
	}
}
