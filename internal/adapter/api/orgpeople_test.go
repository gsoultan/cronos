// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for orgpeople.go.

package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/core/identity"
	"github.com/gsoultan/cronos/internal/platform/token"
)

// asked records which organization it was asked about.
type asked struct{ org string }

func (a *asked) OrgPeople(_ context.Context, org string) ([]identity.OrgMember, error) {
	a.org = org
	return []identity.OrgMember{{ID: "usr_ada", Email: "ada@acme.example", OrgRole: "owner",
		Projects: []identity.ProjectGrant{{Project: "finance", Role: "admin"}}}}, nil
}

func orgPeopleAs(t *testing.T, c token.Claims, query string) (*httptest.ResponseRecorder, *asked) {
	t.Helper()
	signer, err := token.NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	dir := &asked{}
	h := api.NewOrgPeople(dir, api.NewAuthor(signer, nil), quiet())
	req := httptest.NewRequest(http.MethodGet, "/v1/org/people"+query, nil)
	req.Header.Set("Authorization", "Bearer "+mint(t, signer, c))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec, dir
}

// The organization's owners and admins see it; a project admin does not,
// because a project is not the organization.
func TestOnlyTheOrganizationsAdministratorsSeeItsPeople(t *testing.T) {
	for _, c := range []struct {
		name   string
		claims token.Claims
		want   int
	}{
		{"owner", token.Claims{Project: "finance", Role: "admin", OrgRole: "owner"}, http.StatusOK},
		{"org admin", token.Claims{Project: "finance", Role: "viewer", OrgRole: "admin"}, http.StatusOK},
		{"project admin", token.Claims{Project: "finance", Role: "admin"}, http.StatusForbidden},
		{"viewer", token.Claims{Project: "finance", Role: "viewer"}, http.StatusForbidden},
	} {
		rec, _ := orgPeopleAs(t, c.claims, "")
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d: %s", c.name, rec.Code, c.want, rec.Body)
		}
	}
}

// The organization is the session's. A query naming another is ignored.
func TestTheOrganizationIsTheSessions(t *testing.T) {
	rec, dir := orgPeopleAs(t, token.Claims{Project: "finance", Role: "admin", OrgRole: "owner"},
		"?org=globex")
	if rec.Code != http.StatusOK || dir.org != "acme" {
		t.Fatalf("asked about %q (answered %d), want the session's own acme", dir.org, rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"finance"`) {
		t.Fatalf("the answer does not carry the projects: %s", rec.Body)
	}
}
