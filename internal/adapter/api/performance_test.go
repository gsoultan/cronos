// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests who the performance route answers, and that a platform admin is told nothing.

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

type caller struct {
	pr principal.Principal
	ok bool
}

func (a caller) Principal(*http.Request) (principal.Principal, bool) { return a.pr, a.ok }

// costs answers through the real scope check, so the test proves the route
// and the rule together.
type costs struct{}

func (costs) Queries(_ context.Context, pr principal.Principal, _ int, project string) ([]workload.Query, error) {
	projects, err := appwl.Scope(pr, project)
	if err != nil {
		return nil, err
	}
	q := workload.Query{Fingerprint: "abc", Project: "finance", SQL: "select ?", Runs: 3}
	if projects != nil && projects[0] != "finance" {
		return nil, nil
	}
	return []workload.Query{q}, nil
}

func TestThePerformanceRouteAnswersOnlyAdministratorsOfTheOrganization(t *testing.T) {
	cases := []struct {
		name string
		who  caller
		path string
		want int
		rows int
	}{
		{"signed out", caller{}, "", http.StatusUnauthorized, 0},
		{"org owner", caller{principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner}, true}, "", http.StatusOK, 1},
		{"project admin", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, true}, "", http.StatusOK, 1},
		{"project admin asking for another project", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, true}, "&project=sales", http.StatusNotFound, 0},
		{"viewer", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectViewer}, true}, "", http.StatusNotFound, 0},
		{"platform admin, not a member", caller{principal.Principal{OrgID: "acme", Platform: true}, true}, "", http.StatusNotFound, 0},
	}
	for _, c := range cases {
		h := api.NewPerformance(costs{}, c.who, slog.New(slog.NewTextHandler(io.Discard, nil)))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/org/performance/queries?days=7"+c.path, nil))
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", c.name, w.Code, c.want)
			continue
		}
		if c.want == http.StatusOK {
			var body struct{ Queries []workload.Query }
			_ = json.Unmarshal(w.Body.Bytes(), &body)
			if len(body.Queries) != c.rows {
				t.Errorf("%s: %d queries, want %d", c.name, len(body.Queries), c.rows)
			}
		}
	}
}

func TestEachRequestsQueriesAreLabelledWithWhatAskedForThem(t *testing.T) {
	cases := map[string]workload.Origin{
		"/v1/embed/reports/sales":      workload.Embed,
		"/v1/reports/sales":            workload.Portal,
		"/v1/preview":                  workload.Editor,
		"/v1/reports/sales/send":       workload.Schedule,
		"/v1/schedules/monthly/run":    workload.Schedule,
		"/v1/definitions/report/sales": workload.Editor,
	}
	for path, want := range cases {
		var got workload.Origin
		api.Origin(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			got = workload.From(r.Context()).Origin
		})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
		if got != want {
			t.Errorf("%s labelled %q, want %q", path, got, want)
		}
	}
}
