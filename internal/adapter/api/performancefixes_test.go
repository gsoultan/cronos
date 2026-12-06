// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests what the fix routes answer, and that a fix's baseline never leaves.

package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

type fixing struct{}

func (fixing) Apply(_ context.Context, pr principal.Principal, id, how string) (advice.Applied, error) {
	if _, err := appwl.Scope(pr, ""); err != nil {
		return advice.Applied{}, err
	}
	switch {
	case id != "r1":
		return advice.Applied{}, appwl.ErrNoSuchFix
	case how == advice.ByCronos && !pr.CanAdminOrg():
		return advice.Applied{}, appwl.ErrNotAllowed
	case how == advice.ByCronos:
		return advice.Applied{}, appwl.ErrNotRunnable
	}
	return advice.Applied{ID: id, How: how, Status: advice.Done,
		Baseline: map[string]workload.Rollup{"secret-baseline": {Runs: 1}}}, nil
}

func (fixing) Applied(_ context.Context, pr principal.Principal, project string) ([]advice.Applied, error) {
	_, err := appwl.Scope(pr, project)
	return nil, err
}

func TestTheFixRoutes(t *testing.T) {
	owner := caller{principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner}, true}
	admin := caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, true}
	editor := caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectEditor}, true}
	platform := caller{principal.Principal{OrgID: "acme", Platform: true}, true}
	cases := []struct {
		name   string
		who    caller
		method string
		path   string
		body   string
		want   int
	}{
		{"by hand", admin, "POST", "/v1/org/performance/recommendations/r1/apply", `{"how":"hand"}`, http.StatusAccepted},
		{"by Cronos, not allowed here", owner, "POST", "/v1/org/performance/recommendations/r1/apply", `{"how":"cronos"}`, http.StatusConflict},
		{"by Cronos, as a project admin", admin, "POST", "/v1/org/performance/recommendations/r1/apply", `{"how":"cronos"}`, http.StatusNotFound},
		{"unknown fix", owner, "POST", "/v1/org/performance/recommendations/zz/apply", `{"how":"hand"}`, http.StatusNotFound},
		{"editor", editor, "POST", "/v1/org/performance/recommendations/r1/apply", `{"how":"hand"}`, http.StatusNotFound},
		{"platform admin", platform, "GET", "/v1/org/performance/applied", "", http.StatusNotFound},
		{"listing", owner, "GET", "/v1/org/performance/applied", "", http.StatusOK},
	}
	for _, c := range cases {
		mux := http.NewServeMux()
		h := api.NewPerformanceFixes(fixing{}, c.who, slog.New(slog.NewTextHandler(io.Discard, nil)))
		mux.Handle("/v1/org/performance/recommendations/{id}/apply", h)
		mux.Handle("/v1/org/performance/applied", h)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d: %s", c.name, w.Code, c.want, w.Body)
		}
		if strings.Contains(w.Body.String(), "secret-baseline") {
			t.Errorf("%s: the baseline was sent", c.name)
		}
	}
}
