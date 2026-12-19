// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for revisions.go.

package sql_test

import (
	"context"
	"testing"
	"time"
)

/*
A restore is the newest thing to happen to a definition. Saving bytes the
history already held left them at their first date, so after restoring v1 the
history still put v2 on top, reading as if v2 were live.
*/
func TestARestoredVersionIsTheNewest(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	at := StoreNow
	s.WithClock(func() time.Time { return at })

	v1, _ := s.Put(ctx, acme, "Report", "billing", doc("v1"))
	at = at.Add(time.Hour)
	s.Put(ctx, acme, "Report", "billing", doc("v2"))
	at = at.Add(time.Hour)
	s.Put(ctx, acme, "Report", "billing", doc("v1"))

	revs, err := s.Revisions(ctx, acme, "Report", "billing")
	if err != nil {
		t.Fatal(err)
	}
	if len(revs) != 2 || revs[0].Version != v1 || !revs[0].At.Equal(at) {
		t.Errorf("history reads %+v, want %s on top at %s", revs, v1, at)
	}
}

// Who saved it is a person where the saver is one, and the subject otherwise.
func TestARevisionNamesWhoSavedIt(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	if err := s.CreateUser(ctx, dewi(), "a-long-enough-password"); err != nil {
		t.Fatal(err)
	}
	person := acme
	person.Subject = dewi().ID
	s.Put(ctx, person, "Report", "billing", doc("v1"))
	s.Put(ctx, acme, "Report", "billing", doc("v2"))

	revs, _ := s.Revisions(ctx, acme, "Report", "billing")
	by := map[string]bool{}
	for _, r := range revs {
		by[r.By] = true
	}
	if !by["Dewi"] || !by["pipeline"] {
		t.Errorf("history names %v, want Dewi and pipeline", by)
	}
	if other, _ := s.Revisions(ctx, who("other", "p"), "Report", "billing"); len(other) != 0 {
		t.Errorf("another tenant read %d revisions", len(other))
	}
}
