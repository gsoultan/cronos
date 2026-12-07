// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for orgpeople.go.

package sql_test

import (
	"context"
	"testing"

	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
An organization's people are its own accounts and the ones reaching in.

Each with the projects they can enter here, administrators first, and nobody
from another organization who holds nothing here. A guest's home project is
not shown: it belongs to the other tenant.
*/
func TestAnOrganizationListsItsPeopleAcrossProjects(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	orgPerson(t, s, "usr_ada", "acme", "finance")
	orgPerson(t, s, "usr_bo", "acme", "ops")
	orgPerson(t, s, "usr_dewi", "globex", "retail")
	orgPerson(t, s, "usr_eve", "globex", "retail")

	if err := s.GrantOrgRole(ctx, "usr_ada", principal.OrgOwner, "usr_root"); err != nil {
		t.Fatal(err)
	}
	if err := s.GrantMembership(ctx, "usr_bo", "acme", "finance", "editor", "usr_ada"); err != nil {
		t.Fatal(err)
	}
	if err := s.GrantMembership(ctx, "usr_dewi", "acme", "finance", "viewer", "usr_ada"); err != nil {
		t.Fatal(err)
	}

	people, err := s.OrgPeople(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 3 {
		t.Fatalf("listed %d people, want ada, bo and dewi: %+v", len(people), people)
	}
	if people[0].ID != "usr_ada" || people[0].OrgRole != "owner" {
		t.Fatalf("the owner is not first: %+v", people[0])
	}

	byID := map[string]int{}
	for i, p := range people {
		byID[p.ID] = i
	}
	if _, listed := byID["usr_eve"]; listed {
		t.Fatal("somebody from another organization who holds nothing here was listed")
	}

	bo := people[byID["usr_bo"]]
	if len(bo.Projects) != 2 || bo.Projects[0].Project != "ops" || bo.Projects[1].Role != "editor" {
		t.Fatalf("bo's projects: %+v, want ops (home) then finance as editor", bo.Projects)
	}
	if bo.Guest {
		t.Fatal("an account that lives here is marked a guest")
	}

	dewi := people[byID["usr_dewi"]]
	if !dewi.Guest {
		t.Fatal("an account from globex is not marked a guest")
	}
	if len(dewi.Projects) != 1 || dewi.Projects[0].Project != "finance" || dewi.Projects[0].Role != "viewer" {
		t.Fatalf("dewi's projects here: %+v — and her home project must not be one", dewi.Projects)
	}

	// globex, from the other side, is its own two people.
	theirs, err := s.OrgPeople(ctx, "globex")
	if err != nil {
		t.Fatal(err)
	}
	if len(theirs) != 2 {
		t.Fatalf("globex listed %d, want dewi and eve: %+v", len(theirs), theirs)
	}
}
