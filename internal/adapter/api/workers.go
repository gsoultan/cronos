// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// WorkersAPI serves /v1/platform/workers: the platform administrator's view of
// the machines that serve projects to their viewers.

package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

/*
Platform administration, with the same door as PlatformAPI: one check at the
top, 404 to anybody who is not a platform administrator.

What a worker is told to serve is decided here and only here. Nothing a worker
sends can widen it, and nobody inside a project can point a worker at another
project, because a project's own people never reach this handler.
*/

// WorkersAPI serves /v1/platform/workers.
type WorkersAPI struct {
	fleet Fleet
	auth  Principals
	log   *slog.Logger
	now   func() time.Time
}

// NewWorkersAPI wires the handler.
func NewWorkersAPI(f Fleet, a Principals, log *slog.Logger) *WorkersAPI {
	return &WorkersAPI{fleet: f, auth: a, log: log, now: time.Now}
}

// workerView is a worker as the console shows it.
type workerView struct {
	worker.Worker
	Online bool `json:"online"`
}

// ServeHTTP checks the permission once and then dispatches.
func (h *WorkersAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pr, ok := h.auth.Principal(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	if !pr.CanAdminPlatform() {
		fail(w, http.StatusNotFound, "No such endpoint.")
		return
	}
	id := r.PathValue("id")
	rest := strings.TrimPrefix(r.URL.Path, "/v1/platform/workers")
	switch {
	case rest == "" && r.Method == http.MethodGet:
		h.list(w, r)
	case rest == "" && r.Method == http.MethodPost:
		h.add(w, r, pr.Subject)
	case id != "" && strings.HasSuffix(rest, "/enrollment") && r.Method == http.MethodPost:
		h.reissue(w, r, id)
	case id != "" && r.Method == http.MethodGet:
		h.one(w, r, id)
	case id != "" && r.Method == http.MethodPut:
		h.serve(w, r, id)
	case id != "" && r.Method == http.MethodDelete:
		h.remove(w, r, id)
	default:
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
	}
}

func (h *WorkersAPI) list(w http.ResponseWriter, r *http.Request) {
	all, err := h.fleet.Workers(r.Context())
	if err != nil {
		h.log.Error("could not read the workers", "err", err)
		fail(w, http.StatusInternalServerError, "Could not read the workers.")
		return
	}
	out := make([]workerView, 0, len(all))
	for _, wk := range all {
		out = append(out, h.view(wk))
	}
	send(w, http.StatusOK, map[string]any{"workers": out})
}

func (h *WorkersAPI) one(w http.ResponseWriter, r *http.Request, id string) {
	wk, err := h.fleet.Worker(r.Context(), id)
	if err != nil {
		h.refuse(w, err)
		return
	}
	send(w, http.StatusOK, h.view(wk))
}

// add creates a worker and answers with its enrollment token, the only time
// the token is ever shown.
func (h *WorkersAPI) add(w http.ResponseWriter, r *http.Request, by string) {
	var in struct {
		Name   string         `json:"name"`
		Serves []worker.Serve `json:"serves"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		fail(w, http.StatusBadRequest, "Send a name and the projects it serves.")
		return
	}
	wk, token, err := h.fleet.Add(r.Context(), in.Name, in.Serves, by)
	if err != nil {
		h.refuse(w, err)
		return
	}
	h.log.Info("worker added", "worker", wk.ID, "name", wk.Name, "by", by)
	send(w, http.StatusCreated, map[string]any{"worker": h.view(wk), "enrollToken": token})
}

func (h *WorkersAPI) serve(w http.ResponseWriter, r *http.Request, id string) {
	var in struct {
		Serves []worker.Serve `json:"serves"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		fail(w, http.StatusBadRequest, "Send the projects it serves.")
		return
	}
	wk, err := h.fleet.Serve(r.Context(), id, in.Serves)
	if err != nil {
		h.refuse(w, err)
		return
	}
	send(w, http.StatusOK, h.view(wk))
}

func (h *WorkersAPI) reissue(w http.ResponseWriter, r *http.Request, id string) {
	token, err := h.fleet.Reissue(r.Context(), id)
	if err != nil {
		h.refuse(w, err)
		return
	}
	send(w, http.StatusOK, map[string]any{"enrollToken": token})
}

func (h *WorkersAPI) remove(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.fleet.Remove(r.Context(), id); err != nil {
		h.refuse(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *WorkersAPI) view(wk worker.Worker) workerView {
	return workerView{Worker: wk, Online: wk.IsOnline(h.now())}
}

// refuse maps fleet's errors to statuses, and says what was wrong when the
// caller can fix it.
func (h *WorkersAPI) refuse(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, worker.ErrNotFound):
		fail(w, http.StatusNotFound, "No such worker.")
	case errors.Is(err, worker.ErrExists):
		fail(w, http.StatusConflict, "A worker by that name exists.")
	case errors.Is(err, worker.ErrHostTaken):
		fail(w, http.StatusConflict, "That address already answers for another project.")
	case errors.Is(err, worker.ErrInvalid):
		fail(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), "worker: invalid: "))
	default:
		h.log.Error("worker operation failed", "err", err)
		fail(w, http.StatusInternalServerError, "Could not change the worker.")
	}
}
