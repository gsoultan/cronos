// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests who the recommendations route answers, and that a platform admin is told nothing.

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
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// advising answers through the real scope check, with one recommendation in
// finance and one in sales.
type advising struct{}

func (advising) Recommendations(_ context.Context, pr principal.Principal, _ int, project string) ([]advice.Recommendation, error) {
	projects, err := appwl.Scope(pr, project)
	if err != nil {
		return nil, err
	}
	var out []advice.Recommendation
	for _, p := range []string{"finance", "sales"} {
		if projects == nil || projects[0] == p {
			out = append(out, advice.Recommendation{ID: p, Kind: advice.Index, Project: p})
		}
	}
	return out, nil
}

func TestTheRecommendationsRouteAnswersOnlyAdministratorsOfTheOrganization(t *testing.T) {
	cases := []struct {
		name string
		who  caller
		path string
		want int
		recs int
	}{
		{"signed out", caller{}, "", http.StatusUnauthorized, 0},
		{"org owner", caller{principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner}, true}, "", http.StatusOK, 2},
		{"project admin", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, true}, "", http.StatusOK, 1},
		{"project admin asking for another", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, true}, "&project=sales", http.StatusNotFound, 0},
		{"editor", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectEditor}, true}, "", http.StatusNotFound, 0},
		{"platform admin, not a member", caller{principal.Principal{OrgID: "acme", Platform: true}, true}, "", http.StatusNotFound, 0},
	}
	for _, c := range cases {
		h := api.NewPerformanceAdvice(advising{}, c.who, slog.New(slog.NewTextHandler(io.Discard, nil)))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/org/performance/recommendations?days=7"+c.path, nil))
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", c.name, w.Code, c.want)
			continue
		}
		if c.want == http.StatusOK {
			var body struct{ Recommendations []advice.Recommendation }
			_ = json.Unmarshal(w.Body.Bytes(), &body)
			if len(body.Recommendations) != c.recs {
				t.Errorf("%s: %d recommendations, want %d", c.name, len(body.Recommendations), c.recs)
			}
		}
	}
}
