// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Serves a definition's earlier versions, so an author can see and restore them.

package api

import (
	"net/http"
	"strconv"

	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
History serves GET /v1/definitions/{kind}/{name}/versions and
GET /v1/definitions/{kind}/{name}/versions/{version}.

For the people who may change the definition, and only them: an earlier
version can carry SQL or a predicate since replaced for a reason, and nothing
a viewer does needs it. A restore is not a route of its own. The portal
publishes the earlier bytes with If-Match, so a restore is validated, checked
against what reads it and audited exactly as any save is.
*/
func (d *Definitions) History() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pr, ok := d.auth.Principal(r)
		if !ok {
			fail(w, http.StatusUnauthorized, "Not authorised.")
			return
		}
		h, kept := d.store.(publish.History)
		kind, name := canonicalKind(r.PathValue("kind")), r.PathValue("name")
		switch {
		case r.Method != http.MethodGet:
			fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
		case !pr.CanEdit():
			fail(w, http.StatusNotFound, "No such definition.")
		case d.withheld(w, r, pr, kind, name):
		case !kept:
			fail(w, http.StatusNotFound, "This server keeps no history of definitions.")
		case r.PathValue("version") == "":
			d.revisions(w, r, pr, h, kind, name)
		default:
			d.atVersion(w, r, pr, h, kind, name, r.PathValue("version"))
		}
	})
}

func (d *Definitions) revisions(w http.ResponseWriter, r *http.Request, pr principal.Principal,
	h publish.History, kind, name string) {

	revs, err := h.Revisions(r.Context(), pr, kind, name)
	if err != nil {
		d.log.Error("reading history failed", "kind", kind, "name", name, "err", err)
		fail(w, http.StatusInternalServerError, "Could not read the history.")
		return
	}
	if revs == nil {
		// An empty array, never null: a definition read from a directory and
		// never saved here has no history, which is not an error.
		revs = []publish.Revision{}
	}
	send(w, http.StatusOK, map[string]any{"versions": revs})
}

func (d *Definitions) atVersion(w http.ResponseWriter, r *http.Request, pr principal.Principal,
	h publish.History, kind, name, version string) {

	raw, err := h.AtVersion(r.Context(), pr, kind, name, version)
	if err != nil {
		fail(w, http.StatusNotFound, "No such version.")
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	// A version is its content, so this answer never changes.
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("ETag", strconv.Quote(version))
	_, _ = w.Write(raw)
}
