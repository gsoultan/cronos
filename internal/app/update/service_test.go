// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for what a check offers, and what it refuses to.

package update

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/gsoultan/cronos/internal/core/release"
)

type fakeFeed struct{ list []release.Release }

func (f fakeFeed) Releases(context.Context) ([]release.Release, error) { return f.list, nil }
func (f fakeFeed) Fetch(_ context.Context, url string, _ int64) ([]byte, error) {
	return []byte(url), nil
}

type fakeVerifier struct{ refuse string }

func (v fakeVerifier) Verify(sums, _ []byte, tag string) error {
	if tag == v.refuse {
		return errors.New("signed by somebody else")
	}
	return nil
}

type memStore struct {
	check  Check
	policy *release.Policy
	events []Event
}

func (m *memStore) UpdatePolicy(context.Context) (release.Policy, bool, error) {
	if m.policy == nil {
		return release.Policy{}, false, nil
	}
	return *m.policy, true, nil
}
func (m *memStore) SetUpdatePolicy(_ context.Context, p release.Policy, _ string) error {
	m.policy = &p
	return nil
}
func (m *memStore) LastCheck(context.Context) (Check, bool, error) { return m.check, true, nil }
func (m *memStore) SaveCheck(_ context.Context, c Check) error     { m.check = c; return nil }
func (m *memStore) RecordUpdate(_ context.Context, e Event) error {
	m.events = append(m.events, e)
	return nil
}
func (m *memStore) UpdateHistory(context.Context, int) ([]Event, error) { return m.events, nil }

func rel(tag string, signed bool) release.Release {
	v, _ := release.Parse(tag)
	r := release.Release{Version: v, Assets: map[string]string{}}
	if signed {
		r.Assets[release.Checksums] = tag + "/sums"
		r.Assets[release.Signature] = tag + "/bundle"
	}
	return r
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestTheNewestSignedReleaseIsOfferedAndProven(t *testing.T) {
	feed := fakeFeed{list: []release.Release{
		rel("v2.3.0", false), rel("v2.2.0-rc.1", true), rel("v2.1.2", true), rel("v2.2.0", true), rel("v2.0.0", true),
	}}
	s := New(feed, fakeVerifier{}, &memStore{}, "v2.1.0", quiet())
	c, err := s.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// v2.3.0 has no signature and is never offered; the rc is skipped on a
	// release build; v2.2.0 beats v2.1.2.
	if c.Offer == nil || c.Offer.Version.String() != "v2.2.0" || !c.Verified || c.Step != release.Minor {
		t.Fatalf("offered %+v", c)
	}
}

func TestAReleaseWhoseSignatureFailsIsNamedNotOffered(t *testing.T) {
	s := New(fakeFeed{list: []release.Release{rel("v2.2.0", true)}},
		fakeVerifier{refuse: "v2.2.0"}, &memStore{}, "v2.1.0", quiet())
	c, _ := s.Check(context.Background())
	if c.Verified || c.Refused == "" {
		t.Fatalf("an unverified release was shown as verified: %+v", c)
	}
}

func TestABuildThatIsNotAReleaseIsOfferedNothing(t *testing.T) {
	s := New(fakeFeed{list: []release.Release{rel("v9.0.0", true)}},
		fakeVerifier{}, &memStore{}, "4f51af4e9c1d+dirty", quiet())
	c, _ := s.Check(context.Background())
	if c.Offer != nil || c.Failed == "" {
		t.Fatalf("a hand-built server was offered %+v", c.Offer)
	}
}

func TestAPolicyThatCannotBeFollowedIsRefused(t *testing.T) {
	m := &memStore{}
	s := New(fakeFeed{}, fakeVerifier{}, m, "v2.1.0", quiet())
	err := s.SetPolicy(context.Background(), release.Policy{Mode: "sometimes", Hours: 2, Zone: "UTC"}, "o")
	if !errors.Is(err, ErrInvalid) || m.policy != nil {
		t.Fatalf("an unknown mode was saved: %v", err)
	}
	p, _ := s.Policy(context.Background())
	if p != release.Default() {
		t.Fatalf("with nothing chosen the policy is %+v", p)
	}
}
