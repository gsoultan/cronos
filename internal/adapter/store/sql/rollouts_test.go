// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that two servers cannot both take one turn of a rollout.

package sql_test

import (
	"context"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/app/update"
)

func TestARolloutRevisionStopsASecondWriter(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	r := update.Rollout{Target: "v2.2.0", Phase: update.Running, By: "o"}
	if ok, err := s.SaveRollout(ctx, r, 0); err != nil || !ok {
		t.Fatalf("first save: %v %v", ok, err)
	}
	if ok, _ := s.SaveRollout(ctx, r, 0); ok {
		t.Fatal("a second rollout was created over the first")
	}
	got, rev, ok, err := s.Rollout(ctx)
	if err != nil || !ok || got.Target != "v2.2.0" || rev != 1 {
		t.Fatalf("read %+v rev %d %v %v", got, rev, ok, err)
	}
	got.Phase = update.Finished
	if ok, _ := s.SaveRollout(ctx, got, rev); !ok {
		t.Fatal("the current revision was refused")
	}
	if ok, _ := s.SaveRollout(ctx, got, rev); ok {
		t.Fatal("a stale revision was written")
	}
}

func TestHeartbeatsAreKeptAndOldOnesForgotten(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	old := update.Instance{ID: "gone", Host: "h0", Version: "v2.0.0", How: "in-place",
		Started: now.Add(-30 * 24 * time.Hour), Seen: now.Add(-20 * 24 * time.Hour), State: update.Serving}
	if err := s.Heartbeat(ctx, old); err != nil {
		t.Fatal(err)
	}
	i := update.Instance{ID: "a", Host: "h1", Version: "v2.1.0", How: "in-place",
		Started: now, Seen: now, State: update.Returned, Detail: "migration failed"}
	if err := s.Heartbeat(ctx, i); err != nil {
		t.Fatal(err)
	}
	all, err := s.Instances(ctx)
	if err != nil || len(all) != 1 || all[0].Detail != "migration failed" || !all[0].Seen.Equal(now) {
		t.Fatalf("instances %+v %v", all, err)
	}
}
