// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// EmbedRows serves POST /v1/embed/reports/{name}/rows: the rows behind a mark
// an embedded reader clicked.

package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
rowsRequest is a viewer asking for the rows behind one mark of a chart: the
report's own request — output, parameters, filters, sent again as they were
sent to render it — the chart by its place in the output, and the labels the
mark carries. A label left out is not narrowed by.
*/
type rowsRequest struct {
	request
	Block  int     `json:"block"`
	X      *string `json:"x,omitempty"`
	Series *string `json:"series,omitempty"`
}

// EmbedRows serves POST /v1/embed/reports/{name}/rows: the rows behind a mark
// an embedded reader clicked.
type EmbedRows struct {
	embed *Embed
}

// NewEmbedRows wires the handler over the embed handler whose checks it shares.
func NewEmbedRows(e *Embed) *EmbedRows { return &EmbedRows{embed: e} }

// ServeHTTP checks the caller exactly as a render does, then answers the rows.
func (h *EmbedRows) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	claims, name, ok := h.embed.caller(w, r)
	if !ok {
		return
	}
	h.embed.rows(w, r, claims.Principal(), name, claims.Params)
}

// PortalRows serves POST /v1/reports/{name}/rows, with the checks a portal
// read makes.
type PortalRows struct {
	reports *PortalReports
}

// NewPortalRows wires the handler over the portal read whose checks it shares.
func NewPortalRows(p *PortalReports) *PortalRows { return &PortalRows{reports: p} }

// ServeHTTP checks the reader as a portal read does, then answers the rows.
func (h *PortalRows) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "Use POST.")
		return
	}
	pr, name, ok := h.reports.reader(w, r)
	if !ok {
		return
	}
	h.reports.embed.rows(w, r, pr, name, nil)
}

/*
rows answers a rowsRequest for an authenticated caller: the same project, the
same report and the same pinned parameters a render resolves, and the rows of
one mark instead of the whole report.

Audited as a read, because it is the most literal one there is: rows, field by
field.
*/
func (e *Embed) rows(w http.ResponseWriter, r *http.Request, pr principal.Principal,
	name string, pinned map[string]any) {

	var req rowsRequest
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, "The request could not be read.")
		return
	}
	project, err := e.projects.Project(r.Context(), pr)
	if err != nil {
		fail(w, http.StatusNotFound, "No such report.")
		return
	}
	report, err := project.Reports.Report(r.Context(), name)
	if err != nil {
		fail(w, http.StatusNotFound, "No such report.")
		return
	}
	got, err := project.Runner.RowsBehind(r.Context(), report, run.RowsRequest{
		Request: run.Request{Output: req.Output, Params: merge(pinned, req.Params), Filters: req.Filters},
		Block:   req.Block, X: req.X, Series: req.Series,
	}, pr)
	detail := scopeOf(pr)
	detail["view"] = "rows"
	if err != nil {
		audit(r.Context(), e.log, pr, ActionRead, name, Refused, detail)
		if errors.Is(err, run.ErrNotAMark) {
			e.log.Info("mark rows refused", "report", name, "err", err)
			fail(w, http.StatusBadRequest, "That is not a mark of a chart in this report.")
			return
		}
		e.report(w, name, err)
		return
	}
	audit(r.Context(), e.log, pr, ActionRead, name, Allowed, detail)
	send(w, http.StatusOK, got)
}
