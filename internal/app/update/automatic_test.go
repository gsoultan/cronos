// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for what the policy installs by itself, and when.

package update

import (
	"context"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/release"
)

func automaticOn(t *testing.T, p release.Policy, at time.Time, before *Rollout) *shared {
	t.Helper()
	st, m, _, _, ss := cluster(t)
	m.policy = &p
	m.check.At = at
	if before != nil {
		st.r, st.rev = before, 1
	}
	for id, i := range st.servers {
		i.Seen = at
		st.servers[id] = i
	}
	ss[0].now = func() time.Time { return at }
	if err := ss[0].automatic(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}

// 03:00 UTC: inside the default window, 02:00 for two hours.
var night = time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC)

func TestEveryReleaseInstallsInsideTheWindow(t *testing.T) {
	st := automaticOn(t, release.Policy{Mode: release.Every, From: 2, Hours: 2, Zone: "UTC"}, night, nil)
	if st.r == nil || st.r.Target != "v2.2.0" || st.r.By != Automatic {
		t.Fatalf("no rollout started: %+v", st.r)
	}
}

func TestNothingInstallsOutsideTheWindowOrByHand(t *testing.T) {
	noon := night.Add(9 * time.Hour)
	if st := automaticOn(t, release.Policy{Mode: release.Every, From: 2, Hours: 2, Zone: "UTC"}, noon, nil); st.r != nil {
		t.Fatal("installed outside the window")
	}
	if st := automaticOn(t, release.Policy{Mode: release.Manual, From: 2, Hours: 2, Zone: "UTC"}, night, nil); st.r != nil {
		t.Fatal("installed with the policy set to manual")
	}
	// 2.1.0 to 2.2.0 is a minor release, which "bug fixes only" leaves alone.
	if st := automaticOn(t, release.Default(), night, nil); st.r != nil {
		t.Fatal("bug fixes only installed a minor release")
	}
}

func TestAReleaseThatFailedIsNotTriedAgainByItself(t *testing.T) {
	failed := &Rollout{Target: "v2.2.0", Phase: Halted}
	st := automaticOn(t, release.Policy{Mode: release.Every, From: 2, Hours: 2, Zone: "UTC"}, night, failed)
	if st.r.Phase != Halted || st.rev != 1 {
		t.Fatalf("the failed release was tried again: %+v", st.r)
	}
}
