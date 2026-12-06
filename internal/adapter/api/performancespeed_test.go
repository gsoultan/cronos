// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests who a report's Speed route answers.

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

type speeding struct{}

func (speeding) Speed(_ context.Context, pr principal.Principal, project, report string, days int) (advice.ReportSpeed, error) {
	if project == "" {
		project = pr.ProjectID
	}
	if _, err := appwl.Scope(pr, project); err != nil {
		return advice.ReportSpeed{}, err
	}
	return advice.ReportSpeed{Report: report, Project: project, Days: days}, nil
}

func TestTheSpeedRouteAnswersOnlyThoseWhoReadTheProject(t *testing.T) {
	admin := principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}
	cases := []struct {
		name string
		who  caller
		path string
		want int
	}{
		{"signed out", caller{}, "", http.StatusUnauthorized},
		{"project admin", caller{admin, true}, "", http.StatusOK},
		{"project admin asking for another", caller{admin, true}, "&project=sales", http.StatusNotFound},
		{"viewer", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectViewer}, true}, "", http.StatusNotFound},
		{"platform admin, not a member", caller{principal.Principal{OrgID: "acme", Platform: true}, true}, "", http.StatusNotFound},
	}
	for _, c := range cases {
		mux := http.NewServeMux()
		mux.Handle("/v1/org/performance/reports/{name}/speed",
			api.NewPerformanceSpeed(speeding{}, c.who, slog.New(slog.NewTextHandler(io.Discard, nil))))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/org/performance/reports/sales/speed?days=3"+c.path, nil))
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", c.name, w.Code, c.want)
			continue
		}
		if c.want == http.StatusOK {
			var s struct {
				Report string `json:"report"`
				Days   int    `json:"days"`
				Blocks []any  `json:"blocks"`
			}
			_ = json.Unmarshal(w.Body.Bytes(), &s)
			if s.Report != "sales" || s.Days != 3 || s.Blocks == nil {
				t.Errorf("%s: %s", c.name, w.Body.String())
			}
		}
	}
}
