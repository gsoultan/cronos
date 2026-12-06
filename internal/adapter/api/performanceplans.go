// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// PerformancePlans serves how the database planned one of an organization's statements.

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// Plans is where the performance pages read statements' plans from.
type Plans interface {
	Plans(ctx context.Context, pr principal.Principal, project, fingerprint string) ([]workload.Inspection, error)
}

/*
PerformancePlans serves how the database planned one statement.

Behind the same rule as the query list: an organization's administrators read
every project's, a project's administrator their own, and everyone else —
a platform administrator who is not a member included — gets not found.
*/
type PerformancePlans struct {
	plans Plans
	auth  Principals
	log   *slog.Logger
}

// NewPerformancePlans wires the handler.
func NewPerformancePlans(p Plans, a Principals, log *slog.Logger) *PerformancePlans {
	return &PerformancePlans{plans: p, auth: a, log: log}
}

// ServeHTTP handles GET /v1/org/performance/plans/{fingerprint}?project=finance&source=warehouse.
func (h *PerformancePlans) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pr, ok := h.auth.Principal(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
		return
	}
	got, err := h.plans.Plans(r.Context(), pr, r.URL.Query().Get("project"), r.PathValue("fingerprint"))
	switch {
	case errors.Is(err, appwl.ErrNotAllowed):
		fail(w, http.StatusNotFound, "Not found.")
		return
	case err != nil:
		h.log.Error("reading query plans failed", "err", err)
		fail(w, http.StatusInternalServerError, "Could not read query plans.")
		return
	}
	got = fromSource(got, r.URL.Query().Get("source"))
	send(w, http.StatusOK, map[string]any{"plans": got})
}

// fromSource keeps the plans read from one source, or all of them when none
// is named. Never nil, so the page is sent a list.
func fromSource(plans []workload.Inspection, source string) []workload.Inspection {
	out := make([]workload.Inspection, 0, len(plans))
	for _, p := range plans {
		if source == "" || p.Source == source {
			out = append(out, p)
		}
	}
	return out
}
