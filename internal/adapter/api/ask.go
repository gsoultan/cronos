// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Ask serves POST /v1/ask: a question in words, answered with a report block.

package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gsoultan/cronos/internal/app/explain"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// Charting proposes a report block that answers a question about a dataset.
type Charting interface {
	Propose(ctx context.Context, ds definition.Dataset, question string) (definition.Block, error)
}

/*
Ask serves POST /v1/ask: a question in words, answered with a report block.

For the builder, so for whoever may draft a report. What comes back is a block
and not a picture: the builder adds it to the draft and draws it through the
preview, as the person asking, like any block they placed by hand, and the
author can change it from there. The model sees the dataset's visible fields
and the question, and never a row.
*/
type Ask struct {
	projects Projects
	auth     Principals
	charts   Charting
	log      *slog.Logger
}

// NewAsk wires the handler.
func NewAsk(projects Projects, a Principals, c Charting, log *slog.Logger) *Ask {
	return &Ask{projects: projects, auth: a, charts: c, log: log}
}

type askRequest struct {
	Dataset  string `json:"dataset"`
	Question string `json:"question"`
}

// askBody is a dataset's name and a question of at most 500 four-byte runes.
const askBody = 8 << 10

func (h *Ask) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pr, in, ok := h.read(w, r)
	if !ok {
		return
	}
	ds, ok := h.dataset(w, r, pr, in.Dataset)
	if !ok {
		return
	}
	blk, err := h.charts.Propose(r.Context(), ds, in.Question)
	// The question's length and never its words, as for an explanation.
	detail := map[string]any{"question": len(in.Question)}
	if err != nil {
		detail["reason"] = err.Error()
		audit(r.Context(), h.log, pr, ActionAsk, ds.Name, Refused, detail)
		h.refuse(w, err)
		return
	}
	audit(r.Context(), h.log, pr, ActionAsk, ds.Name, Allowed, detail)
	send(w, http.StatusOK, map[string]any{"block": blk})
}

// read admits an author and decodes the question.
func (h *Ask) read(w http.ResponseWriter, r *http.Request) (principal.Principal, askRequest, bool) {
	var in askRequest
	pr, ok := h.auth.Principal(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return pr, in, false
	}
	if !pr.CanEdit() {
		fail(w, http.StatusForbidden, "You may not draft reports in this project.")
		return pr, in, false
	}
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "Use POST.")
		return pr, in, false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, askBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		fail(w, http.StatusBadRequest, "The request could not be read.")
		return pr, in, false
	}
	return pr, in, true
}

// dataset finds the named dataset in the caller's own project.
func (h *Ask) dataset(w http.ResponseWriter, r *http.Request, pr principal.Principal,
	name string) (definition.Dataset, bool) {

	project, err := h.projects.Project(r.Context(), pr)
	if err != nil {
		fail(w, http.StatusForbidden, "You may not draft reports in this project.")
		return definition.Dataset{}, false
	}
	for _, ds := range project.Definitions.Datasets() {
		if ds.Name == name {
			return ds, true
		}
	}
	fail(w, http.StatusNotFound, "There is no such dataset in this project.")
	return definition.Dataset{}, false
}

// refuse maps a failure to what an author can do about it. The provider's own
// error reaches the log and nowhere else.
func (h *Ask) refuse(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, explain.ErrInvalid):
		fail(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), explain.ErrInvalid.Error()+": "))
	case errors.Is(err, explain.ErrNoChart):
		fail(w, http.StatusUnprocessableEntity, strings.TrimPrefix(err.Error(), explain.ErrNoChart.Error()+": "))
	case errors.Is(err, explain.ErrDeclined):
		fail(w, http.StatusUnprocessableEntity, "No chart came of that. Try asking it another way.")
	default:
		h.log.Warn("ask failed", "err", err)
		fail(w, http.StatusBadGateway, "Asking is not available right now. Try again in a moment.")
	}
}
