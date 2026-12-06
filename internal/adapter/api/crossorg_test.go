// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for moving a session between organizations, and for listing them.

package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/core/identity"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/platform/token"
)

// twoOrgs is somebody at home in acme who also belongs to one project in
// globex, as a viewer; globex has two projects and initech one.
func twoOrgs(t *testing.T, roles map[string]principal.Role) (orgLike, *token.Signer) {
	t.Helper()
	signer, err := token.NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	return orgLike{
		projects:  []string{"finance", "ops"},
		member:    map[string]string{"finance": "editor"},
		elsewhere: map[string][]string{"globex": {"retail", "wholesale"}, "initech": {"tps"}},
		away:      []identity.Membership{{Org: "globex", Project: "retail", Role: "viewer"}},
		roles:     roles,
	}, signer
}

func enterIn(t *testing.T, h *api.EnterProject, tok, org, project string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/v1/auth/project",
		strings.NewReader(`{"org":"`+org+`","project":"`+project+`"}`))
	r.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func sessionFrom(t *testing.T, signer *token.Signer, rec *httptest.ResponseRecorder) principal.Principal {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	var out struct{ Token string }
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	c, err := signer.Verify(out.Token, token.Portal)
	if err != nil {
		t.Fatalf("the session it handed back does not verify: %v", err)
	}
	return c.Principal()
}

/*
TestAnOwnerAtHomeIsNobodyElsewhere is the containment that matters most once a
session can cross organizations.

The owner of acme names a project in globex, where they hold one viewer
membership in another project and no organization role. The project exists,
and an org role read from the session — the one already in hand — would let
them in as an owner. It must not: a role at home is not a role anywhere else.
*/
func TestAnOwnerAtHomeIsNobodyElsewhere(t *testing.T) {
	o, signer := twoOrgs(t, nil)
	h := api.NewEnterProject(o, api.NewAuthor(signer, nil), signer, quiet())
	owner := mint(t, signer, token.Claims{Project: "finance", Role: "editor", OrgRole: "owner"})

	for _, c := range []struct{ org, project string }{
		{"globex", "wholesale"}, // exists, and they are not in it
		{"initech", "tps"},      // an organization they have nothing in
		{"globex", "nowhere"},
	} {
		if rec := enterIn(t, h, owner, c.org, c.project); rec.Code != http.StatusNotFound {
			t.Errorf("%s/%s: got %d, want 404 — the home organization's role "+
				"crossed into another", c.org, c.project, rec.Code)
		}
	}
}

/*
TestAMemberEntersAnotherOrganizationAsWhatTheyAreThere is the feature: a
membership in another organization is a place the session can go, and it
arrives there with that membership's role and that organization's role — none,
here — never the ones it left with.
*/
func TestAMemberEntersAnotherOrganizationAsWhatTheyAreThere(t *testing.T) {
	o, signer := twoOrgs(t, nil)
	h := api.NewEnterProject(o, api.NewAuthor(signer, nil), signer, quiet())
	owner := mint(t, signer, token.Claims{Project: "finance", Role: "editor", OrgRole: "owner"})

	pr := sessionFrom(t, signer, enterIn(t, h, owner, "globex", "retail"))
	if pr.OrgID != "globex" || pr.ProjectID != "retail" {
		t.Fatalf("landed in %s/%s", pr.OrgID, pr.ProjectID)
	}
	if pr.OrgRole != principal.None || pr.CanAdminOrg() {
		t.Errorf("arrived in globex as %q — acme's owner role travelled with them", pr.OrgRole)
	}
	if pr.ProjectRole != principal.ProjectViewer || pr.CanEdit() {
		t.Errorf("arrived as %q, and the membership says viewer", pr.ProjectRole)
	}
}

// An administrator of the other organization enters any of its projects, as
// they would at home, and carries that organization's role and no other.
func TestAnAdminOfAnotherOrganizationEntersAnyOfItsProjects(t *testing.T) {
	o, signer := twoOrgs(t, map[string]principal.Role{"globex": principal.OrgAdmin})
	h := api.NewEnterProject(o, api.NewAuthor(signer, nil), signer, quiet())
	member := mint(t, signer, token.Claims{Project: "finance", Role: "editor", OrgRole: "member"})

	pr := sessionFrom(t, signer, enterIn(t, h, member, "globex", "wholesale"))
	if pr.OrgRole != principal.OrgAdmin || !pr.CanAdminProject() {
		t.Errorf("arrived as org %q, administering the project: %v; want globex's admin role",
			pr.OrgRole, pr.CanAdminProject())
	}
	if rec := enterIn(t, h, member, "initech", "tps"); rec.Code != http.StatusNotFound {
		t.Errorf("and walked into initech too: %d", rec.Code)
	}
}

// Asking what is on offer in an organization they are not in answers nothing,
// the same as one that does not exist.
func TestAnotherOrganizationsProjectsAreNotListedToAnOutsider(t *testing.T) {
	o, signer := twoOrgs(t, nil)
	h := api.NewEnterProject(o, api.NewAuthor(signer, nil), signer, quiet())
	owner := mint(t, signer, token.Claims{Project: "finance", OrgRole: "owner"})

	for org, want := range map[string]int{"initech": 0, "globex": 1, "acme": 2} {
		req := httptest.NewRequest(http.MethodGet, "/v1/auth/project?org="+org, nil)
		req.Header.Set("Authorization", "Bearer "+owner)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var out struct{ Projects []struct{ Project string } }
		if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		if len(out.Projects) != want {
			t.Errorf("%s offers %d projects, want %d: %+v", org, len(out.Projects), want, out.Projects)
		}
	}
}

/*
TestTheOrganizationsOnOfferAreTheAccountsOwn is the switcher's list.

Acme as its owner with both projects, globex as a member with the one they are
in, and initech — which exists, and where they hold nothing — not at all.
*/
func TestTheOrganizationsOnOfferAreTheAccountsOwn(t *testing.T) {
	o, signer := twoOrgs(t, map[string]principal.Role{"acme": principal.OrgOwner})
	h := api.NewOrganizations(o, api.NewAuthor(signer, nil), quiet())

	req := httptest.NewRequest(http.MethodGet, "/v1/auth/orgs", nil)
	req.Header.Set("Authorization", "Bearer "+
		mint(t, signer, token.Claims{Project: "finance", OrgRole: "owner"}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Orgs []struct {
			Org, Role string
			Projects  int
		}
		Current string
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, o := range out.Orgs {
		got[o.Org] = o.Role + "/" + string(rune('0'+o.Projects))
	}
	want := map[string]string{"acme": "owner/2", "globex": "member/1"}
	if len(got) != len(want) || got["acme"] != want["acme"] || got["globex"] != want["globex"] {
		t.Fatalf("got %v, want %v", got, want)
	}
	if out.Current != "acme" {
		t.Errorf("current is %q", out.Current)
	}
}

// An embed token is nobody's account, and lists nothing.
func TestAnEmbedTokenListsNoOrganizations(t *testing.T) {
	o, signer := twoOrgs(t, nil)
	h := api.NewOrganizations(o, api.NewAuthor(signer, nil), quiet())
	embed, err := signer.Mint(token.Claims{
		Audience: token.Embed, Org: "acme", Project: "finance", Subject: "cust-1",
	}, api.SessionLifetime)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/orgs", nil)
	req.Header.Set("Authorization", "Bearer "+embed)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("an embed token was told where its subject belongs: %s", rec.Body.String())
	}
}
