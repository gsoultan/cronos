// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// WorkerLink serves /v1/worker: the endpoints a worker calls, authenticated by
// its own key rather than by anybody's session.

package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/app/fleet"
	"github.com/gsoultan/cronos/internal/core/worker"
)

/*
The platform's side of the connection a worker opens.

Always the worker calling out, never the platform calling in: that is what lets
a worker sit behind a firewall or a Cloudflare Tunnel with no port open. A
worker is a machine, not a person, so it carries a key of its own and no
session; a person's session presented here opens nothing, and a worker key
presented anywhere else is not a session either, because nothing else reads
this header's cwk_ form.

Enrollment is the one unauthenticated call, and it is limited where it is
mounted: a token is 24 random bytes, but an endpoint that answers as fast as it
is asked is still one somebody can lean on.
*/

// WorkerLink serves /v1/worker.
type WorkerLink struct {
	fleet Fleet
	snaps Snapshotter
	jobs  Relayer
	log   *slog.Logger
}

// NewWorkerLink wires the handler.
func NewWorkerLink(f Fleet, log *slog.Logger) *WorkerLink { return &WorkerLink{fleet: f, log: log} }

// WithSnapshots lets workers sync the organizations they serve.
func (h *WorkerLink) WithSnapshots(s Snapshotter) *WorkerLink { h.snaps = s; return h }

// WithJobs lets workers run queries for sources only they reach.
func (h *WorkerLink) WithJobs(j Relayer) *WorkerLink { h.jobs = j; return h }

// ServeHTTP dispatches by path.
func (h *WorkerLink) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/v1/worker/enroll" && r.Method == http.MethodPost:
		h.enroll(w, r)
	case r.URL.Path == "/v1/worker/hello" && r.Method == http.MethodPost:
		h.hello(w, r)
	case r.URL.Path == "/v1/worker/snapshot" && r.Method == http.MethodGet && h.snaps != nil:
		h.snapshot(w, r)
	case r.URL.Path == "/v1/worker/jobs" && r.Method == http.MethodGet && h.jobs != nil:
		h.take(w, r)
	case strings.HasPrefix(r.URL.Path, "/v1/worker/jobs/") && r.Method == http.MethodPost && h.jobs != nil:
		h.finish(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
	}
}

// enroll trades a one-time token for the worker's own key.
func (h *WorkerLink) enroll(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		fail(w, http.StatusBadRequest, "Send the enrollment token.")
		return
	}
	wk, key, err := h.fleet.Enroll(r.Context(), strings.TrimSpace(in.Token))
	if errors.Is(err, worker.ErrEnrollment) {
		fail(w, http.StatusUnauthorized, "That enrollment token is not valid. Ask for a new one.")
		return
	}
	if err != nil {
		h.log.Error("could not enroll a worker", "err", err)
		fail(w, http.StatusInternalServerError, "Could not enroll.")
		return
	}
	h.log.Info("worker enrolled", "worker", wk.ID, "name", wk.Name)
	send(w, http.StatusOK, map[string]any{"worker": wk, "key": key})
}

// hello is a worker checking in: it is told what it serves, and the platform
// learns it is alive.
func (h *WorkerLink) hello(w http.ResponseWriter, r *http.Request) {
	wk, ok := h.Worker(w, r)
	if !ok {
		return
	}
	send(w, http.StatusOK, map[string]any{"worker": wk})
}

/*
snapshot sends one organization's share of the platform to a worker that
serves it, or 304 when the worker already holds exactly that.

The organization is the worker's to ask for; the projects are not. Which
projects of it the worker serves is read from the platform's own record of the
worker, so a worker cannot widen what it is sent by asking differently.
*/
func (h *WorkerLink) snapshot(w http.ResponseWriter, r *http.Request) {
	wk, ok := h.Worker(w, r)
	if !ok {
		return
	}
	protocol, _ := strconv.Atoi(r.Header.Get("Cronos-Worker-Protocol"))
	snap, err := h.snaps.For(r.Context(), wk, r.URL.Query().Get("org"), protocol)
	switch {
	case errors.Is(err, fleet.ErrNotServed):
		fail(w, http.StatusForbidden, "This worker does not serve that organization.")
		return
	case errors.Is(err, fleet.ErrProtocol):
		fail(w, http.StatusUpgradeRequired, err.Error())
		return
	case err != nil:
		h.log.Error("could not build a snapshot", "worker", wk.ID, "err", err)
		fail(w, http.StatusInternalServerError, "Could not build the snapshot.")
		return
	}
	w.Header().Set("ETag", `"`+snap.Digest+`"`)
	if r.Header.Get("If-None-Match") == `"`+snap.Digest+`"` {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	send(w, http.StatusOK, snap)
}

// Worker recognises the calling worker by its key, or answers 401 and
// reports false. Exported for the other worker-facing handlers to share.
func (h *WorkerLink) Worker(w http.ResponseWriter, r *http.Request) (worker.Worker, bool) {
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || !worker.IsKey(key) {
		fail(w, http.StatusUnauthorized, "A worker key is required.")
		return worker.Worker{}, false
	}
	wk, err := h.fleet.Recognise(r.Context(), key, r.Header.Get("Cronos-Worker-Version"))
	if errors.Is(err, worker.ErrKey) {
		fail(w, http.StatusUnauthorized, "That worker key is not valid.")
		return worker.Worker{}, false
	}
	if err != nil {
		h.log.Error("could not recognise a worker", "err", err)
		fail(w, http.StatusInternalServerError, "Could not check the worker key.")
		return worker.Worker{}, false
	}
	return wk, true
}

// longPoll is how long a worker's ask for jobs waits for one. Under the
// thirty seconds a proxy in front of the platform commonly allows.
const longPoll = 25 * time.Second

// answerBytes bounds one relayed answer.
const answerBytes = 256 << 20

// take is a worker's long poll for the queries waiting for it.
func (h *WorkerLink) take(w http.ResponseWriter, r *http.Request) {
	wk, ok := h.Worker(w, r)
	if !ok {
		return
	}
	jobs, err := h.jobs.Take(r.Context(), wk, longPoll)
	if err != nil {
		h.log.Error("could not hand a worker its jobs", "worker", wk.ID, "err", err)
		fail(w, http.StatusInternalServerError, "Could not read the jobs.")
		return
	}
	if jobs == nil {
		jobs = []worker.Job{}
	}
	send(w, http.StatusOK, map[string]any{"jobs": jobs})
}

// finish is a worker's answer to a job it took. A job it was not handed is
// 404, whoever's it is.
func (h *WorkerLink) finish(w http.ResponseWriter, r *http.Request) {
	wk, ok := h.Worker(w, r)
	if !ok {
		return
	}
	var answer worker.Answer
	// Rows, so far larger than the requests decodeJSON is sized for: bounded
	// by the source's row cap on the worker, and by this.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, answerBytes)).Decode(&answer); err != nil {
		fail(w, http.StatusBadRequest, "Send the answer.")
		return
	}
	err := h.jobs.Finish(r.Context(), wk, strings.TrimPrefix(r.URL.Path, "/v1/worker/jobs/"), answer)
	switch {
	case errors.Is(err, worker.ErrNotFound):
		fail(w, http.StatusNotFound, "No such job for this worker. Its asker may have given up.")
	case err != nil:
		h.log.Error("could not record a worker's answer", "worker", wk.ID, "err", err)
		fail(w, http.StatusInternalServerError, "Could not record the answer.")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
