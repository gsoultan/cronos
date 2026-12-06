// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// PerformanceFixes makes a recommended fix and says how it did.

package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// Fixes is where the performance pages make a fix and read how it did.
type Fixes interface {
	Apply(ctx context.Context, pr principal.Principal, id, how string) (advice.Applied, error)
	Applied(ctx context.Context, pr principal.Principal, project string) ([]advice.Applied, error)
}

/*
PerformanceFixes makes a recommended fix and says how it did.

POST …/recommendations/{id}/apply with {"how": "cronos"} has Cronos run it,
where a source on that database allows schema changes and the caller
administers the organization; {"how": "hand"} records that somebody ran it
themselves. Both are audited with the SQL. GET …/applied lists the fixes
made, each with its statements' time before and since.
*/
type PerformanceFixes struct {
	fixes Fixes
	auth  Principals
	log   *slog.Logger
}

// NewPerformanceFixes wires the handler.
func NewPerformanceFixes(f Fixes, p Principals, log *slog.Logger) *PerformanceFixes {
	return &PerformanceFixes{fixes: f, auth: p, log: log}
}

func (h *PerformanceFixes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pr, ok := h.auth.Principal(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	switch {
	case r.PathValue("id") != "" && r.Method == http.MethodPost:
		h.apply(w, r, pr)
	case r.PathValue("id") == "" && r.Method == http.MethodGet:
		h.list(w, r, pr)
	default:
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
	}
}

func (h *PerformanceFixes) apply(w http.ResponseWriter, r *http.Request, pr principal.Principal) {
	var in struct {
		How string `json:"how"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in); err != nil {
		fail(w, http.StatusBadRequest, `Send {"how": "cronos"} or {"how": "hand"}.`)
		return
	}
	id := r.PathValue("id")
	a, err := h.fixes.Apply(r.Context(), pr, id, in.How)
	detail := map[string]any{"how": in.How, "sql": a.SQL, "database": a.Database}
	if err != nil {
		audit(r.Context(), h.log, pr, ActionFixApply, id, Refused, detail)
		h.refuse(w, err)
		return
	}
	audit(r.Context(), h.log, pr, ActionFixApply, id, Allowed, detail)
	a.Baseline = nil
	send(w, http.StatusAccepted, a)
}

func (h *PerformanceFixes) list(w http.ResponseWriter, r *http.Request, pr principal.Principal) {
	list, err := h.fixes.Applied(r.Context(), pr, r.URL.Query().Get("project"))
	if err != nil {
		h.refuse(w, err)
		return
	}
	if list == nil {
		list = []advice.Applied{}
	}
	send(w, http.StatusOK, map[string]any{"applied": list})
}

func (h *PerformanceFixes) refuse(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, appwl.ErrNotAllowed), errors.Is(err, appwl.ErrNoSuchFix):
		fail(w, http.StatusNotFound, "Not found.")
	case errors.Is(err, appwl.ErrNotRunnable):
		fail(w, http.StatusConflict,
			"Cronos may not run this fix: none of the sources on this database allows schema changes, or the fix is a script to run by hand.")
	case errors.Is(err, appwl.ErrRunning):
		fail(w, http.StatusConflict, "This fix is already running.")
	default:
		h.log.Error("making a fix failed", "err", err)
		fail(w, http.StatusInternalServerError, "Could not make the fix.")
	}
}
