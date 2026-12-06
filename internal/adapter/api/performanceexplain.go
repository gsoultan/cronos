// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// PerformanceExplain says in plain words what a recommendation found.

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gsoultan/cronos/internal/app/explain"
	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// Recommending finds one recommendation as the caller may see it.
type Recommending interface {
	Recommendation(ctx context.Context, pr principal.Principal, id string) (advice.Recommendation, error)
}

// Advising writes a recommendation's plain-language paragraph.
type Advising interface {
	Advise(ctx context.Context, r advice.Recommendation) (explain.Answer, error)
}

/*
PerformanceExplain serves POST /v1/org/performance/recommendations/{id}/explain.

The recommendation is looked up as the caller sees it, so what reaches the
model is only what they could read on the page; a recommendation they cannot
see is not found, the same as everywhere on these pages.
*/
type PerformanceExplain struct {
	recs   Recommending
	writer Advising
	auth   Principals
	log    *slog.Logger
}

// NewPerformanceExplain wires the handler.
func NewPerformanceExplain(r Recommending, w Advising, p Principals, log *slog.Logger) *PerformanceExplain {
	return &PerformanceExplain{recs: r, writer: w, auth: p, log: log}
}

// ServeHTTP handles the request.
func (h *PerformanceExplain) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pr, ok := h.auth.Principal(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
		return
	}
	rec, err := h.recs.Recommendation(r.Context(), pr, r.PathValue("id"))
	switch {
	case errors.Is(err, appwl.ErrNotAllowed), errors.Is(err, appwl.ErrNoSuchFix):
		fail(w, http.StatusNotFound, "Not found.")
		return
	case err != nil:
		h.log.Error("finding a recommendation to explain failed", "err", err)
		fail(w, http.StatusInternalServerError, "Could not explain this recommendation.")
		return
	}
	a, err := h.writer.Advise(r.Context(), rec)
	if err != nil {
		h.log.Warn("explaining a recommendation failed", "err", err)
		fail(w, http.StatusBadGateway, "The model could not explain this one. The checks below say what was found.")
		return
	}
	send(w, http.StatusOK, a)
}
