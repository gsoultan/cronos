// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Performance serves what an organization's report queries cost.

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// Workload is where the performance pages read query costs from.
type Workload interface {
	Queries(ctx context.Context, pr principal.Principal, days int, project string) ([]workload.Query, error)
}

/*
Performance serves what an organization's report queries cost.

At the organization's level, because a datasource in one project and one in
another can be the same database, and an index on it is one decision for
both. Who may read which projects is the service's answer (workload.Scope):
an organization's owners and administrators, every project; a project's
administrator, theirs. Everyone else — a platform administrator who is not a
member included — is told there is nothing here, which is the same answer an
organization with no queries gets.
*/
type Performance struct {
	workload Workload
	auth     Principals
	log      *slog.Logger
}

// NewPerformance wires the handler.
func NewPerformance(w Workload, a Principals, log *slog.Logger) *Performance {
	return &Performance{workload: w, auth: a, log: log}
}

// ServeHTTP handles GET /v1/org/performance/queries?days=7&project=finance.
func (h *Performance) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	qs, err := h.workload.Queries(r.Context(), pr, days, r.URL.Query().Get("project"))
	switch {
	case errors.Is(err, appwl.ErrNotAllowed):
		fail(w, http.StatusNotFound, "Not found.")
		return
	case err != nil:
		h.log.Error("reading query workload failed", "err", err)
		fail(w, http.StatusInternalServerError, "Could not read query performance.")
		return
	}
	if qs == nil {
		qs = []workload.Query{}
	}
	send(w, http.StatusOK, map[string]any{"days": min(max(days, 1), appwl.MaxDays), "queries": qs})
}
