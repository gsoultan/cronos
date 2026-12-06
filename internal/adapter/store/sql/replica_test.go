// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for replica.go: what an organization's snapshot holds, and what it
// must never hold.

package sql_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	store "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/app/vault"
	"github.com/gsoultan/cronos/internal/core/worker"
)

// twoOrgs is a platform holding Impack and Mulford, each with a report, a
// person, a group and a secret.
func twoOrgs(t *testing.T) *store.Store {
	t.Helper()
	ctx := context.Background()
	s := open(t)
	for _, org := range []string{"impack", "mulford"} {
		pr := who(org, "main")
		if _, err := s.Put(ctx, pr, "Report", "sales", doc(org+"-sales")); err != nil {
			t.Fatal(err)
		}
		orgPerson(t, s, "usr_"+org, org, "main")
		if err := s.GrantMembership(ctx, "usr_"+org, org, "main", "viewer", "usr_root"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.CreateGroup(ctx, pr, org+"-team", nil); err != nil {
			t.Fatal(err)
		}
		if err := s.PutSecret(ctx, vault.Stored{Org: org, Project: "main", Name: "db_password",
			Sealed: []byte(org + "-sealed"), UpdatedAt: StoreNow, UpdatedBy: "usr_root"}); err != nil {
			t.Fatal(err)
		}
	}
	// Somebody in neither served project.
	orgPerson(t, s, "usr_stranger", "impack", "other")
	return s
}

// The test the whole feature rests on: a worker serving Mulford is sent
// nothing of Impack's, not a definition, a person, a group or a secret.
func TestAnOrganizationsSnapshotHoldsNothingOfAnother(t *testing.T) {
	s := twoOrgs(t)
	tables, secrets, err := s.Export(context.Background(), "mulford", []string{"main"})
	if err != nil {
		t.Fatal(err)
	}
	all, _ := json.Marshal(tables)
	for _, leak := range []string{"impack", "usr_stranger"} {
		if strings.Contains(string(all), leak) {
			t.Fatalf("Mulford's snapshot mentions %q:\n%s", leak, all)
		}
	}
	for _, want := range []string{"mulford-sales", "usr_mulford", "mulford-team"} {
		if !strings.Contains(string(all), want) {
			t.Fatalf("Mulford's snapshot is missing %q", want)
		}
	}
	if len(secrets) != 1 || secrets[0].Org != "mulford" {
		t.Fatalf("secrets %+v", secrets)
	}
	if len(tables["cronos_users"]) != 1 {
		t.Fatalf("%d people, want Mulford's one", len(tables["cronos_users"]))
	}
}

func TestASnapshotRoundTripsIntoAWorkersStore(t *testing.T) {
	ctx := context.Background()
	tables, _, err := twoOrgs(t).Export(ctx, "mulford", []string{"main"})
	if err != nil {
		t.Fatal(err)
	}
	// Through JSON, as it travels.
	raw, _ := json.Marshal(tables)
	var got map[string][]worker.Row
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	local := open(t)
	if err := local.Replace(ctx, got); err != nil {
		t.Fatal(err)
	}
	body, err := local.Get(ctx, who("mulford", "main"), "Report", "sales")
	if err != nil || !strings.Contains(string(body), "mulford-sales") {
		t.Fatalf("the worker cannot read the report: %q %v", body, err)
	}
	// A second sync with the report deleted on the platform deletes it here.
	got["cronos_definitions"] = nil
	if err := local.Replace(ctx, got); err != nil {
		t.Fatal(err)
	}
	if _, err := local.Get(ctx, who("mulford", "main"), "Report", "sales"); err == nil {
		t.Fatal("a report deleted on the platform is still on the worker")
	}
}

func TestASnapshotCannotWriteATableItDoesNotReplicate(t *testing.T) {
	err := open(t).Replace(context.Background(), map[string][]worker.Row{
		"cronos_platform_admins": {{"user_id": "usr_mallory", "granted_at": "x", "granted_by": "x"}},
	})
	if err == nil {
		t.Fatal("a snapshot made somebody a platform administrator on the worker")
	}
}

func TestSignOutEverywhereOnTheWorkerSurvivesASync(t *testing.T) {
	ctx := context.Background()
	local := open(t)
	ada := worker.Row{"id": "usr_ada", "email": "ada@mulford.id", "password": "x", "org": "mulford",
		"project": "main", "role": "viewer", "created_at": "2026-12-01T00:00:00Z"}
	later := map[string][]worker.Row{"cronos_users": {ada},
		"cronos_sessions_cut": {{"user_id": "usr_ada", "at": "2026-12-06T10:00:00Z"}}}
	if err := local.Replace(ctx, later); err != nil {
		t.Fatal(err)
	}
	earlier := map[string][]worker.Row{"cronos_users": {ada}, "cronos_sessions_cut": {{"user_id": "usr_ada", "at": "2026-12-01T10:00:00Z"}}}
	if err := local.Replace(ctx, earlier); err != nil {
		t.Fatal(err)
	}
	if _, _, since := local.Active(ctx, "usr_ada"); since.Format("2006-01-02") != "2026-12-06" {
		t.Fatalf("the line is at %v: a sync undid a sign-out", since)
	}
}
