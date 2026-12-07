// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that the update policy, last check and history round-trip.

package sql_test

import (
	"context"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/app/update"
	"github.com/gsoultan/cronos/internal/core/release"
)

func TestUpdatesRoundTrip(t *testing.T) {
	s := open(t)
	ctx := context.Background()

	if _, ok, err := s.UpdatePolicy(ctx); ok || err != nil {
		t.Fatalf("a fresh store has a policy: %v %v", ok, err)
	}
	p := release.Policy{Mode: release.Every, From: 23, Hours: 3, Zone: "Asia/Jakarta"}
	if err := s.SetUpdatePolicy(ctx, p, "owner"); err != nil {
		t.Fatal(err)
	}
	p.Mode = release.Manual
	if err := s.SetUpdatePolicy(ctx, p, "owner"); err != nil {
		t.Fatal(err)
	}
	if got, ok, _ := s.UpdatePolicy(ctx); !ok || got != p {
		t.Errorf("policy %+v, want %+v", got, p)
	}

	v, _ := release.Parse("v2.2.0")
	c := update.Check{At: time.Now().UTC().Truncate(time.Second), Running: "v2.1.0",
		Offer: &release.Release{Version: v, Notes: "n"}, Step: release.Minor, Verified: true}
	if err := s.SaveCheck(ctx, c); err != nil {
		t.Fatal(err)
	}
	if got, ok, _ := s.LastCheck(ctx); !ok || !got.Verified || got.Offer.Version != v {
		t.Errorf("check %+v", got)
	}

	at := time.Now().UTC()
	for i, o := range []string{update.Checked, update.Done, update.RolledBack} {
		_ = s.RecordUpdate(ctx, update.Event{ID: update.NewID(), At: at.Add(time.Duration(i) * time.Second),
			From: "v2.1.0", To: "v2.2.0", Outcome: o, By: "owner"})
	}
	h, err := s.UpdateHistory(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 2 || h[0].Outcome != update.RolledBack {
		t.Errorf("history %+v: want the rollback first and no check", h)
	}
}
