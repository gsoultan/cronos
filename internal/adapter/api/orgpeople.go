// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// OrgPeople serves the organization's people, across its projects.

package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gsoultan/cronos/internal/core/identity"
)

// OrgRoster is who can reach anything in an organization.
type OrgRoster interface {
	OrgPeople(ctx context.Context, org string) ([]identity.OrgMember, error)
}

/*
OrgPeople answers GET /v1/org/people: everybody in the session's organization,
with the projects each of them can enter and as what.

The question a project's own list cannot answer — "what can Dewi reach here?"
— without opening every project in turn. For the organization's owners and
admins only; anybody else is refused rather than shown an empty list, because
an empty list reads as "nobody is here".

The organization is the session's, never one named in the request.
*/
type OrgPeople struct {
	dir  OrgRoster
	auth Principals
	log  *slog.Logger
}

// NewOrgPeople serves /v1/org/people.
func NewOrgPeople(dir OrgRoster, a Principals, log *slog.Logger) *OrgPeople {
	return &OrgPeople{dir: dir, auth: a, log: log}
}

func (h *OrgPeople) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
		return
	}
	pr, ok := h.auth.Principal(r)
	if !ok || pr.Subject == "" {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	if !pr.CanAdminOrg() {
		fail(w, http.StatusForbidden, "Only the organization's owners and admins may see who is in it.")
		return
	}
	people, err := h.dir.OrgPeople(r.Context(), pr.OrgID)
	if err != nil {
		h.log.Error("could not list the organization's people", "org", pr.OrgID, "err", err)
		fail(w, http.StatusInternalServerError, "Could not read the people.")
		return
	}
	send(w, http.StatusOK, map[string]any{"org": pr.OrgID, "people": people})
}
