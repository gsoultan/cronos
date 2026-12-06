// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Moves serves moving a project's reports to another datasource.

package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gsoultan/cronos/internal/app/move"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/tables"
)

// moveRequest is every step's body; each reads the fields it needs.
type moveRequest struct {
	From   string        `json:"from"`
	To     string        `json:"to"`
	Table  string        `json:"table"`
	Target string        `json:"target"`
	Tuning tables.Tuning `json:"tuning"`
	Report string        `json:"report"`
	Final  []string      `json:"final"`
	Edits  []move.Edit   `json:"datasets"`
	Moved  []move.Moved  `json:"moved"`
}

/*
Moves serves POST /v1/moves/{step}: plan, copy, compare, apply and undo.

A project administrator's, and only theirs: copying writes tables into a
database the project reads, and applying changes what every report reading
the moved datasets shows. The service checks the same; this answers 403
before a body is read.
*/
type Moves struct {
	projects Projects
	auth     Principals
	log      *slog.Logger
}

// NewMoves wires the handler.
func NewMoves(projects Projects, a Principals, log *slog.Logger) *Moves {
	return &Moves{projects: projects, auth: a, log: log}
}

// ServeHTTP handles POST /v1/moves/{step}.
func (h *Moves) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pr, ok := h.auth.Principal(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	if !pr.CanAdminProject() {
		fail(w, http.StatusForbidden, "Moving reports to another source is for the project's administrators.")
		return
	}
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
		return
	}
	project, err := h.projects.Project(r.Context(), pr)
	if err != nil || project.Moves == nil {
		fail(w, http.StatusNotFound, "This deployment has no sources to move between.")
		return
	}
	var in moveRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		fail(w, http.StatusBadRequest, "The body is not a move request.")
		return
	}
	out, err := h.step(r, project.Moves, pr, r.PathValue("step"), in)
	if err != nil {
		h.log.Info("move step failed", "step", r.PathValue("step"), "from", in.From, "to", in.To, "err", err)
		fail(w, moveStatus(err), err.Error())
		return
	}
	send(w, http.StatusOK, out)
}

func (h *Moves) step(r *http.Request, m Moving, pr principal.Principal, step string, in moveRequest) (any, error) {
	ctx := r.Context()
	switch step {
	case "plan":
		return m.Plan(ctx, pr, in.From, in.To)
	case "copy":
		return m.Copy(ctx, pr, in.From, in.To, in.Table, in.Target, in.Tuning)
	case "compare":
		return m.Compare(ctx, pr, in.From, in.To, in.Report, in.Final)
	case "apply":
		return m.Move(ctx, pr, in.From, in.To, in.Edits, in.Final)
	case "undo":
		return m.Undo(ctx, pr, in.Moved)
	}
	return nil, errUnknownStep
}

var errUnknownStep = errors.New("no such step: plan, copy, compare, apply or undo")

// moveStatus says whose the failure is. The text is sent whole: the caller
// is the project's administrator, and the driver's sentence is the only one
// that says which grant, column or table was wrong.
func moveStatus(err error) int {
	switch {
	case errors.Is(err, errUnknownStep):
		return http.StatusNotFound
	case errors.Is(err, move.ErrForbidden), errors.Is(err, publish.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, move.ErrStale), errors.Is(err, publish.ErrStale):
		return http.StatusConflict
	case errors.Is(err, move.ErrSource), errors.Is(err, move.ErrRefused), errors.Is(err, move.ErrNoHistory),
		errors.Is(err, tables.ErrUnsupported):
		return http.StatusUnprocessableEntity
	}
	return http.StatusBadGateway
}
