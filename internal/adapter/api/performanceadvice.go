// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// PerformanceAdvice serves what to change to make an organization's reports faster.

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// Advisor is where the performance pages read recommendations from.
type Advisor interface {
	Recommendations(ctx context.Context, pr principal.Principal, days int, project string) ([]advice.Recommendation, error)
}

/*
PerformanceAdvice serves what to change to make an organization's reports
faster, behind the same rule as the query list: an organization's
administrators read every project's, a project's administrator their own,
and everyone else — a platform administrator who is not a member included —
gets not found.
*/
type PerformanceAdvice struct {
	advisor Advisor
	auth    Principals
	log     *slog.Logger
}

// NewPerformanceAdvice wires the handler.
func NewPerformanceAdvice(a Advisor, p Principals, log *slog.Logger) *PerformanceAdvice {
	return &PerformanceAdvice{advisor: a, auth: p, log: log}
}

// ServeHTTP handles GET /v1/org/performance/recommendations?days=7&project=finance.
func (h *PerformanceAdvice) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pr, ok := h.auth.Principal(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
		return
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days == 0 {
		days = 7
	}
	recs, err := h.advisor.Recommendations(r.Context(), pr, days, r.URL.Query().Get("project"))
	switch {
	case errors.Is(err, appwl.ErrNotAllowed):
		fail(w, http.StatusNotFound, "Not found.")
		return
	case err != nil:
		h.log.Error("auditing query workload failed", "err", err)
		fail(w, http.StatusInternalServerError, "Could not work out recommendations.")
		return
	}
	if recs == nil {
		recs = []advice.Recommendation{}
	}
	send(w, http.StatusOK, map[string]any{"days": min(max(days, 1), appwl.MaxDays), "recommendations": recs})
}
