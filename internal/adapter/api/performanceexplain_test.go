// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a recommendation is explained only to somebody who may see it.

package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/app/explain"
	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
)

type oneRec struct{}

func (oneRec) Recommendation(_ context.Context, pr principal.Principal, id string) (advice.Recommendation, error) {
	projects, err := appwl.Scope(pr, "")
	if err != nil {
		return advice.Recommendation{}, err
	}
	if id != "f1" || (projects != nil && projects[0] != "finance") {
		return advice.Recommendation{}, appwl.ErrNoSuchFix
	}
	return advice.Recommendation{ID: "f1", Project: "finance"}, nil
}

type writer struct{ asked *int }

func (w writer) Advise(context.Context, advice.Recommendation) (explain.Answer, error) {
	*w.asked++
	return explain.Answer{Text: "It reads the whole table."}, nil
}

func TestARecommendationIsExplainedOnlyToThoseWhoSeeIt(t *testing.T) {
	cases := []struct {
		name string
		who  caller
		id   string
		want int
	}{
		{"finance admin", caller{principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}, true}, "f1", http.StatusOK},
		{"sales admin", caller{principal.Principal{OrgID: "acme", ProjectID: "sales", ProjectRole: principal.ProjectAdmin}, true}, "f1", http.StatusNotFound},
		{"unknown id", caller{principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner}, true}, "zz", http.StatusNotFound},
		{"platform admin", caller{principal.Principal{OrgID: "acme", Platform: true}, true}, "f1", http.StatusNotFound},
	}
	for _, c := range cases {
		asked := 0
		mux := http.NewServeMux()
		mux.Handle("/v1/org/performance/recommendations/{id}/explain",
			api.NewPerformanceExplain(oneRec{}, writer{&asked}, c.who, slog.New(slog.NewTextHandler(io.Discard, nil))))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/org/performance/recommendations/"+c.id+"/explain", nil))
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", c.name, w.Code, c.want)
		}
		if (c.want == http.StatusOK) != (asked == 1) {
			t.Errorf("%s: the model was asked %d times", c.name, asked)
		}
	}
}
