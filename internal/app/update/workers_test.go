// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for which release workers are told to run.

package update

import (
	"context"
	"testing"

	"github.com/gsoultan/cronos/internal/core/release"
)

func TestWorkersAreGivenThePlatformsOwnReleaseOnceSettled(t *testing.T) {
	ctx := context.Background()
	feed := fakeFeed{list: []release.Release{rel("v2.2.0", true), rel("v2.1.0", true)}}
	st := &shared{servers: map[string]Instance{}, r: &Rollout{Phase: Running}, rev: 1}
	s := New(feed, fakeVerifier{}, &memStore{}, "2.1.0", quiet()).Installing(st, &host{}, &backups{})
	if _, ok := s.ForWorkers(ctx); ok {
		t.Fatal("workers were moved while the platform was")
	}
	st.r.Phase = Finished
	r, ok := s.ForWorkers(ctx)
	if !ok || r.Version.String() != "v2.1.0" {
		t.Fatalf("workers were given %v (%v), not the platform's own v2.1.0", r.Version, ok)
	}
	if b, err := s.WorkerFile(ctx, "SHA256SUMS"); err != nil || string(b) != "v2.1.0/sums" {
		t.Fatalf("file: %q %v", b, err)
	}
	if _, err := s.WorkerFile(ctx, "../../etc/passwd"); err == nil {
		t.Fatal("a file the release does not list was fetched")
	}
}
