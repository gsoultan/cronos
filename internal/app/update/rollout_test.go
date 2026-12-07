// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for a rollout across two servers sharing one store.

package update

import (
	"context"
	"errors"
	"testing"
	"time"
)

// shared is the store both servers coordinate through.
type shared struct {
	servers map[string]Instance
	r       *Rollout
	rev     int64
}

func (s *shared) Heartbeat(_ context.Context, i Instance) error { s.servers[i.ID] = i; return nil }
func (s *shared) Instances(context.Context) ([]Instance, error) {
	var out []Instance
	for _, i := range s.servers {
		out = append(out, i)
	}
	return out, nil
}
func (s *shared) Rollout(context.Context) (Rollout, int64, bool, error) {
	if s.r == nil {
		return Rollout{}, s.rev, false, nil
	}
	r := *s.r
	r.Steps = append([]Step(nil), s.r.Steps...)
	return r, s.rev, true, nil
}
func (s *shared) SaveRollout(_ context.Context, r Rollout, rev int64) (bool, error) {
	if rev != s.rev {
		return false, nil
	}
	s.r, s.rev = &r, s.rev+1
	return true, nil
}

// host is one server's own binary.
type host struct {
	self      Instance
	staged    string
	restarted int
	fail      error
}

func (h *host) Self() Instance { return h.self }
func (h *host) Archive(v string) (string, string) {
	return "cronos_" + v + "_linux_amd64.tar.gz", "cronosd"
}
func (h *host) Stage(_ context.Context, v, _ string, _, _ []byte) error {
	if h.fail != nil {
		return h.fail
	}
	h.staged = v
	return nil
}
func (h *host) Restart(string) { h.restarted++ }

type backups struct{ taken int }

func (b *backups) Ready() error { return nil }
func (b *backups) Take(context.Context, string) (string, error) {
	b.taken++
	return "/var/lib/cronos/backups/one", nil
}

func cluster(t *testing.T) (*shared, *memStore, *backups, [2]*host, [2]*Service) {
	t.Helper()
	now := time.Now().UTC()
	st := &shared{servers: map[string]Instance{}}
	offer := rel("v2.2.0", true)
	offer.Assets["cronos_v2.2.0_linux_amd64.tar.gz"] = "archive"
	m := &memStore{check: Check{Offer: &offer, Verified: true}}
	b := &backups{}
	var hs [2]*host
	var ss [2]*Service
	for i, id := range []string{"a", "b"} {
		hs[i] = &host{self: Instance{ID: id, Host: id, Version: "v2.1.0", How: "in-place",
			Started: now.Add(time.Duration(i) * time.Minute), Seen: now, State: Serving}}
		st.servers[id] = hs[i].self
		ss[i] = New(fakeFeed{}, fakeVerifier{}, m, "v2.1.0", quiet()).Installing(st, hs[i], b)
	}
	return st, m, b, hs, ss
}

func TestARolloutMovesOneServerAtATimeAndBacksUpOnce(t *testing.T) {
	ctx := context.Background()
	st, m, b, hs, ss := cluster(t)
	if _, err := ss[1].Apply(ctx, "owner@example.com", "v2.2.0"); err != nil {
		t.Fatal(err)
	}
	if _, err := ss[1].Apply(ctx, "owner@example.com", "v2.2.0"); !errors.Is(err, ErrBusy) {
		t.Fatalf("a second rollout started alongside the first: %v", err)
	}
	// b ticks first, but it is a's turn: a started earlier.
	_ = ss[1].Tick(ctx)
	if hs[1].restarted != 0 || hs[0].restarted != 0 {
		t.Fatal("a server moved out of turn")
	}
	_ = ss[0].Tick(ctx)
	if hs[0].staged != "v2.2.0" || hs[0].restarted != 1 || b.taken != 1 {
		t.Fatalf("a did not take its turn: %+v, %d backups", hs[0], b.taken)
	}
	// a ticking again while restarting must not start a second download.
	_ = ss[0].Tick(ctx)
	if hs[0].restarted != 1 {
		t.Fatal("a restarted twice")
	}
	// a comes back on probation: not yet healthy, b still waits.
	a := hs[0].self
	a.Version, a.State, a.Seen = "2.2.0", Probation, time.Now().UTC()
	st.servers["a"] = a
	_ = ss[1].Tick(ctx)
	if st.r.Steps[0].State != Updating {
		t.Fatalf("a server on probation counted as healthy: %+v", st.r.Steps[0])
	}
	a.State = Serving
	st.servers["a"] = a
	_ = ss[1].Tick(ctx) // marks a healthy
	_ = ss[1].Tick(ctx) // b's turn
	if hs[1].restarted != 1 || b.taken != 1 {
		t.Fatalf("b did not follow, or backed up again: %d backups", b.taken)
	}
	bi := hs[1].self
	bi.Version, bi.Seen = "v2.2.0", time.Now().UTC()
	st.servers["b"] = bi
	_ = ss[0].Tick(ctx)
	_ = ss[0].Tick(ctx)
	if st.r.Phase != Finished {
		t.Fatalf("rollout did not finish: %+v", st.r)
	}
	last := m.events[len(m.events)-1]
	if last.Outcome != Done || last.To != "v2.2.0" {
		t.Fatalf("history says %+v", last)
	}
}

func TestAServerThatWentBackHaltsTheRollout(t *testing.T) {
	ctx := context.Background()
	st, m, _, hs, ss := cluster(t)
	if _, err := ss[0].Apply(ctx, "o", "v2.2.0"); err != nil {
		t.Fatal(err)
	}
	_ = ss[0].Tick(ctx)
	a := hs[0].self
	a.State, a.Detail, a.Seen = Returned, "v2.2.0 did not start: migration 22 failed", time.Now().UTC()
	st.servers["a"] = a
	_ = ss[1].Tick(ctx)
	if st.r.Phase != Halted || hs[1].restarted != 0 {
		t.Fatalf("the rollout went on after a server went back: %+v", st.r)
	}
	if last := m.events[len(m.events)-1]; last.Outcome != Failed {
		t.Fatalf("history says %+v", last)
	}
}

func TestAFailedDownloadLeavesTheServerAndHalts(t *testing.T) {
	ctx := context.Background()
	st, _, _, hs, ss := cluster(t)
	hs[0].fail = errors.New("checksum does not match")
	if _, err := ss[0].Apply(ctx, "o", "v2.2.0"); err != nil {
		t.Fatal(err)
	}
	_ = ss[0].Tick(ctx)
	if hs[0].restarted != 0 || st.r.Phase != Halted || st.r.Steps[0].Detail != "checksum does not match" {
		t.Fatalf("got %+v", st.r)
	}
}

func TestOnlyTheReleaseTheCheckProvedCanBeApplied(t *testing.T) {
	_, _, _, _, ss := cluster(t)
	_, err := ss[0].Apply(context.Background(), "o", "v9.9.9")
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("applied a release nobody checked: %v", err)
	}
}
