// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests who may read which projects' performance, and that a platform admin reads none.

package workload_test

import (
	"context"
	"errors"
	"testing"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/principal"
)

func TestOnlyOrganizationAndProjectAdministratorsReadPerformance(t *testing.T) {
	orgAdmin := principal.Principal{OrgID: "acme", ProjectID: "finance", OrgRole: principal.OrgAdmin}
	projAdmin := principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}
	editor := principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectEditor}
	platform := principal.Principal{OrgID: "acme", Platform: true}

	cases := []struct {
		name    string
		pr      principal.Principal
		project string
		want    []string
		err     error
	}{
		{"org admin, every project", orgAdmin, "", nil, nil},
		{"org admin, one project", orgAdmin, "sales", []string{"sales"}, nil},
		{"project admin, own", projAdmin, "", []string{"finance"}, nil},
		{"project admin, another", projAdmin, "sales", nil, appwl.ErrNotAllowed},
		{"editor", editor, "", nil, appwl.ErrNotAllowed},
		{"platform admin who is not a member", platform, "", nil, appwl.ErrNotAllowed},
	}
	for _, c := range cases {
		got, err := appwl.Scope(c.pr, c.project)
		if !errors.Is(err, c.err) || len(got) != len(c.want) || (len(got) == 1 && got[0] != c.want[0]) {
			t.Errorf("%s: got %v, %v; want %v, %v", c.name, got, err, c.want, c.err)
		}
	}
}

func TestAnotherOrganizationsQueriesAreNeverRead(t *testing.T) {
	store := &memStore{}
	rec := appwl.NewRecorder(store, quiet)
	mine, theirs := sample("orders", 1), sample("orders", 1)
	theirs.Org = "globex"
	rec.Record(mine)
	rec.Record(theirs)
	_ = rec.Flush(context.Background())

	svc := appwl.NewService(store)
	pr := principal.Principal{OrgID: "acme", ProjectID: "finance", OrgRole: principal.OrgOwner}
	qs, err := svc.Queries(context.Background(), pr, 3650, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) != 1 || qs[0].Runs != 1 {
		t.Fatalf("read %+v — another organization's runs leaked in", qs)
	}
}
