// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// EnterProject moves a session into another project, or another organization.

package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"

	"strings"

	"github.com/gsoultan/cronos/internal/core/identity"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/platform/token"
)

// OrgProjects is what this handler may ask about an organization, and about
// where one person belongs inside it.
type OrgProjects interface {
	ProjectsInOrg(ctx context.Context, org string) ([]string, error)
	// MembershipIn is the role somebody holds in one project, if any. Asked
	// per request rather than filtered out of a list, because the answer
	// decides whether to admit them.
	MembershipIn(ctx context.Context, userID, org, project string) (string, bool, error)
	MembershipsOf(ctx context.Context, userID string) ([]identity.Membership, error)
	// OrgRoleIn is the role somebody holds in one named organization. A role
	// at home is not a role anywhere else, so it is asked per organization.
	OrgRoleIn(ctx context.Context, userID, org string) (principal.Role, error)
}

/*
EnterProject moves a session into another project, in this organization or in
another one the account belongs to.

The half of the org role that makes it worth having. An org owner or admin may
enter any project in their organization without a membership in it — which is
what somebody needs at six in the morning when a report is broken in a project
they were never added to, and what every product lacking it grows a back door
instead of.

And the half of docs/tenancy.md that said a user belongs to many organizations
and switches between them. A membership names its organization; entering a
project in another one is entering that membership, with that organization's
role read fresh and the home organization's left behind.

Nothing here widens what they may do. It changes which project the session
names, and it changes it by minting a new token rather than by trusting one the
caller sends.
*/
type EnterProject struct {
	projects OrgProjects
	auth     Principals
	signer   *token.Signer
	log      *slog.Logger
}

// NewEnterProject serves /v1/auth/project.
func NewEnterProject(p OrgProjects, a Principals, s *token.Signer, log *slog.Logger) *EnterProject {
	return &EnterProject{projects: p, auth: a, signer: s, log: log}
}

func (h *EnterProject) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
		return
	}
	pr, ok := h.auth.Principal(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	if r.Method == http.MethodGet {
		h.list(w, r, pr, firstOf(r.URL.Query().Get("org"), pr.OrgID))
		return
	}
	var in struct {
		Org     string `json:"org"`
		Project string `json:"project"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil || in.Project == "" {
		fail(w, http.StatusBadRequest, "Name a project.")
		return
	}
	h.enter(w, r, pr, firstOf(in.Org, pr.OrgID), in.Project)
}

/*
orgRoleIn is the role this session holds in an organization.

The session's own where it is already in that organization, because that is
what was read at sign-in and revoking it cuts the session. Anywhere else it is
read now, and an account with no row there holds none — the owner of one
tenant arriving in the next as its owner is the bug this exists to prevent.
*/
func (h *EnterProject) orgRoleIn(r *http.Request, pr principal.Principal, org string) (principal.Role, error) {
	if org == pr.OrgID {
		return pr.OrgRole, nil
	}
	return h.projects.OrgRoleIn(r.Context(), pr.Subject, org)
}

// adminsOrg is whether a role administers its organization: the same two
// roles CanAdminOrg names, asked of a role that is not yet in a session.
func adminsOrg(role principal.Role) bool {
	return principal.Principal{OrgRole: role}.CanAdminOrg()
}

/*
admit decides whether this session may enter org/project, and as what.

Two ways in, and they grant different things.

A member enters a project they belong to, with the role that membership gives
them — read from the store on this request, never carried over from the
session they are in. An editor in finance who is a viewer in ops arrives in ops
as a viewer, and the way that goes wrong is to reuse the role already in hand.

An organization owner or admin enters any project in that organization with no
project role at all, because effective() promotes the org role and a project
grant left beside it would outlive the revocation of the org one.

The organization role checked is the one held in the organization being
entered — not CanAdminProject, which is true for every project admin too and
would let each of them walk into every other project of their organization.

found is false for a project they cannot enter and for one that does not
exist, which are the same thing from here: telling them apart enumerates an
organization's projects for anybody with a login.
*/
func (h *EnterProject) admit(r *http.Request, pr principal.Principal,
	org, project string) (role string, orgRole principal.Role, member, found bool, err error) {

	if orgRole, err = h.orgRoleIn(r, pr, org); err != nil {
		return "", "", false, false, err
	}
	role, member, err = h.projects.MembershipIn(r.Context(), pr.Subject, org, project)
	if err != nil || member {
		return role, orgRole, member, member, err
	}
	if !adminsOrg(orgRole) {
		return "", orgRole, false, false, nil
	}
	projects, err := h.projects.ProjectsInOrg(r.Context(), org)
	if err != nil {
		return "", orgRole, false, false, err
	}
	return "", orgRole, false, slices.Contains(projects, project), nil
}

func (h *EnterProject) enter(w http.ResponseWriter, r *http.Request,
	pr principal.Principal, org, project string) {

	role, orgRole, member, found, err := h.admit(r, pr, org, project)
	if err != nil {
		h.log.Error("could not decide entry to a project", "err", err)
		fail(w, http.StatusInternalServerError, "Could not do that.")
		return
	}
	if !found {
		fail(w, http.StatusNotFound, "No such project you can enter.")
		return
	}

	issued, err := h.signer.Mint(token.Claims{
		Audience: token.Portal,
		Role:     role,
		OrgRole:  string(orgRole),
		Org:      org, Project: project, Subject: pr.Subject,
		Platform: pr.Platform,
	}, SessionLifetime)
	if err != nil {
		h.log.Error("could not mint a session", "err", err)
		fail(w, http.StatusInternalServerError, "Could not do that.")
		return
	}

	// What they arrived as, and how. An audit line saying only the org role
	// would describe a member's move as an administrator's.
	how, granted := "membership", role
	if !member {
		how, granted = "organization role", string(orgRole)
	}
	h.log.Info("entered a project", "user", pr.Subject, "from", pr.OrgID+"/"+pr.ProjectID,
		"project", org+"/"+project, "via", how, "role", granted)
	audit(r.Context(), h.log, pr, ActionEnterProject, org+"/"+project, Allowed,
		map[string]any{"role": granted, "via": how, "org": org})
	/*
	   The roles as well as the token, because the caller cannot answer them.

	   A person is an editor in one project and a viewer in the next, and an
	   owner in one organization and a member in the next; the token carries
	   whichever this is. Role is empty where they arrive on an organization
	   role and hold no membership — which is not "no access", it is the state
	   the org role is read alongside.
	*/
	send(w, http.StatusOK, map[string]string{
		"token": issued, "org": org, "project": project,
		"role": role, "orgRole": string(orgRole),
	})
}

/*
list is where this session may go in one organization, which is what a
switcher needs to offer.

Their memberships there, and for an owner or admin of it every project in it —
the same two ways in that the POST admits, answered before somebody picks
rather than after. A switcher that offers what the endpoint then refuses is
worse than no switcher.

Another organization than the session's is answered the same way, and answers
an empty list where they belong to nothing: the same as an organization that
does not exist, so asking is no way to learn which ones do.
*/
func (h *EnterProject) list(w http.ResponseWriter, r *http.Request, pr principal.Principal, org string) {
	type entry struct {
		Project string `json:"project"`
		Role    string `json:"role"`
		Via     string `json:"via"`
	}

	mine, err := h.projects.MembershipsOf(r.Context(), pr.Subject)
	if err != nil {
		h.log.Error("could not list memberships", "err", err)
		fail(w, http.StatusInternalServerError, "Could not do that.")
		return
	}
	orgRole, err := h.orgRoleIn(r, pr, org)
	if err != nil {
		h.log.Error("could not read an organization role", "err", err)
		fail(w, http.StatusInternalServerError, "Could not do that.")
		return
	}

	out := make([]entry, 0, len(mine))
	seen := map[string]bool{}
	for _, m := range mine {
		if m.Org != org {
			continue
		}
		out = append(out, entry{Project: m.Project, Role: m.Role, Via: "membership"})
		seen[m.Project] = true
	}

	if adminsOrg(orgRole) {
		all, err := h.projects.ProjectsInOrg(r.Context(), org)
		if err != nil {
			h.log.Error("could not list projects", "err", err)
			fail(w, http.StatusInternalServerError, "Could not do that.")
			return
		}
		for _, p := range all {
			// A membership says more than the org role does: it names a role,
			// and it survives the org role being taken away.
			if !seen[p] {
				out = append(out, entry{Project: p, Via: "organization role"})
			}
		}
	}

	slices.SortFunc(out, func(a, b entry) int { return strings.Compare(a.Project, b.Project) })
	current := ""
	if org == pr.OrgID {
		current = pr.ProjectID
	}
	send(w, http.StatusOK, map[string]any{
		"org": org, "orgRole": string(orgRole), "projects": out, "current": current,
	})
}
