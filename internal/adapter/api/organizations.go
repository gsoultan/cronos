// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Organizations lists the organizations an account may enter.

package api

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/gsoultan/cronos/internal/core/identity"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// Affiliations is where one account belongs, across every organization.
type Affiliations interface {
	MembershipsOf(ctx context.Context, userID string) ([]identity.Membership, error)
	OrgRolesOf(ctx context.Context, userID string) (map[string]principal.Role, error)
	ProjectsInOrg(ctx context.Context, org string) ([]string, error)
}

/*
Organizations answers GET /v1/auth/orgs: every organization this account may
enter, with the role it holds there and how many projects it could open.

What the organization switcher draws. Read from the account rather than the
session, because the session names one organization and the question is about
all of them; and limited to the account's own memberships and roles, so it
names no organization they are not in. A platform administrator is no
exception — administering the deployment is not belonging to its tenants.
*/
type Organizations struct {
	of   Affiliations
	auth Principals
	log  *slog.Logger
}

// NewOrganizations serves /v1/auth/orgs.
func NewOrganizations(of Affiliations, a Principals, log *slog.Logger) *Organizations {
	return &Organizations{of: of, auth: a, log: log}
}

// organization is one entry: an id, the role held there, and a count.
type organization struct {
	Org      string `json:"org"`
	Role     string `json:"role"`
	Projects int    `json:"projects"`
}

func (h *Organizations) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
		return
	}
	pr, ok := h.auth.Principal(r)
	if !ok || pr.Subject == "" {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	out, err := h.organizations(r.Context(), pr)
	if err != nil {
		h.log.Error("could not list organizations", "err", err)
		fail(w, http.StatusInternalServerError, "Could not do that.")
		return
	}
	send(w, http.StatusOK, map[string]any{"orgs": out, "current": pr.OrgID})
}

/*
organizations gathers them: one per organization of a membership or a role,
and the session's own organization always, so the switcher never says somebody
belongs nowhere while they are looking at one.

The count is what they could open — all of an organization's projects where
they administer it, their memberships where they do not — so it agrees with the
list the project switcher shows once they get there.
*/
func (h *Organizations) organizations(ctx context.Context, pr principal.Principal) ([]organization, error) {
	mine, err := h.of.MembershipsOf(ctx, pr.Subject)
	if err != nil {
		return nil, err
	}
	roles, err := h.of.OrgRolesOf(ctx, pr.Subject)
	if err != nil {
		return nil, err
	}

	where := map[string]map[string]bool{pr.OrgID: {}}
	for _, m := range mine {
		if where[m.Org] == nil {
			where[m.Org] = map[string]bool{}
		}
		where[m.Org][m.Project] = true
	}
	for org, role := range roles {
		if where[org] == nil {
			where[org] = map[string]bool{}
		}
		if !adminsOrg(role) {
			continue
		}
		all, err := h.of.ProjectsInOrg(ctx, org)
		if err != nil {
			return nil, err
		}
		for _, p := range all {
			where[org][p] = true
		}
	}

	out := make([]organization, 0, len(where))
	for org, projects := range where {
		role := roles[org]
		if role == principal.None {
			role = principal.OrgMember
		}
		out = append(out, organization{Org: org, Role: string(role), Projects: len(projects)})
	}
	slices.SortFunc(out, func(a, b organization) int { return strings.Compare(a.Org, b.Org) })
	return out, nil
}
