// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// PerformanceSpeed serves how long one report takes to open, for its Speed tab.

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

// Speeds is where a report's Speed tab reads from.
type Speeds interface {
	Speed(ctx context.Context, pr principal.Principal, project, report string, days int) (advice.ReportSpeed, error)
}

// PerformanceSpeed serves a report's speed, behind the rule the performance
// pages share: not found for anybody who may not read the project's.
type PerformanceSpeed struct {
	speeds Speeds
	auth   Principals
	log    *slog.Logger
}

// NewPerformanceSpeed wires the handler.
func NewPerformanceSpeed(s Speeds, p Principals, log *slog.Logger) *PerformanceSpeed {
	return &PerformanceSpeed{speeds: s, auth: p, log: log}
}

// ServeHTTP handles GET /v1/org/performance/reports/{name}/speed?days=7&project=finance.
func (h *PerformanceSpeed) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	s, err := h.speeds.Speed(r.Context(), pr, r.URL.Query().Get("project"), r.PathValue("name"), days)
	switch {
	case errors.Is(err, appwl.ErrNotAllowed):
		fail(w, http.StatusNotFound, "Not found.")
		return
	case err != nil:
		h.log.Error("reading a report's speed failed", "err", err)
		fail(w, http.StatusInternalServerError, "Could not work out how long the report takes.")
		return
	}
	if s.Blocks == nil {
		s.Blocks = []advice.BlockSpeed{}
	}
	if s.Fixes == nil {
		s.Fixes = []advice.SpeedFix{}
	}
	send(w, http.StatusOK, s)
}
