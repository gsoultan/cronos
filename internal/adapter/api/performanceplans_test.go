// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests who the plans route answers, and that a platform admin is told nothing.

package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// planned answers through the real scope check, holding one plan in
// finance, read from warehouse, and one in sales, read from lake.
type planned struct{}

func (planned) Plans(_ context.Context, pr principal.Principal, project, fp string) ([]workload.Inspection, error) {
	projects, err := appwl.Scope(pr, project)
	if err != nil {
		return nil, err
	}
	var out []workload.Inspection
	for p, source := range map[string]string{"finance": "warehouse", "sales": "lake"} {
		if fp == "abc" && (projects == nil || projects[0] == p) {
			out = append(out, workload.Inspection{Org: pr.OrgID, Project: p, Source: source, Fingerprint: fp})
		}
	}
	return out, nil
}

func TestThePlansRouteAnswersOnlyAdministratorsOfTheOrganization(t *testing.T) {
	cases := []struct {
		name  string
		who   caller
		path  string
		want  int
		plans int
	}{
		{"signed out", caller{}, "abc", http.StatusUnauthorized, 0},
		{"org admin", caller{principal.Principal{OrgID: "acme", OrgRole: principal.OrgAdmin}, true}, "abc", http.StatusOK, 2},
		{"org admin, one project", caller{principal.Principal{OrgID: "acme", OrgRole: principal.OrgAdmin}, true}, "abc?project=sales", http.StatusOK, 1},
		{"project admin", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, true}, "abc", http.StatusOK, 1},
		{"project admin asking for another", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, true}, "abc?project=sales", http.StatusNotFound, 0},
		{"org admin, one source", caller{principal.Principal{OrgID: "acme", OrgRole: principal.OrgAdmin}, true}, "abc?source=warehouse", http.StatusOK, 1},
		{"unknown statement", caller{principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner}, true}, "nope", http.StatusOK, 0},
		{"viewer", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectViewer}, true}, "abc", http.StatusNotFound, 0},
		{"platform admin, not a member", caller{principal.Principal{OrgID: "acme", Platform: true}, true}, "abc", http.StatusNotFound, 0},
	}
	for _, c := range cases {
		mux := http.NewServeMux()
		mux.Handle("/v1/org/performance/plans/{fingerprint}",
			api.NewPerformancePlans(planned{}, c.who, slog.New(slog.NewTextHandler(io.Discard, nil))))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/org/performance/plans/"+c.path, nil))
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", c.name, w.Code, c.want)
			continue
		}
		if c.want == http.StatusOK {
			var body struct{ Plans []workload.Inspection }
			_ = json.Unmarshal(w.Body.Bytes(), &body)
			if len(body.Plans) != c.plans || (body.Plans == nil) {
				t.Errorf("%s: %d plans, want %d (%s)", c.name, len(body.Plans), c.plans, w.Body)
			}
		}
	}
}
