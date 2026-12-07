// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Service checks the feed, verifies the newest release and keeps the policy.

package update

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/gsoultan/cronos/internal/core/release"
)

// proofLimit bounds SHA256SUMS and its bundle: a few kilobytes each in fact.
const proofLimit = 1 << 20

// Service is the update use case.
type Service struct {
	rollouts Rollouts
	apply    Applier
	backups  Backups
	feed     Feed
	verify   Verifier
	store    Store
	running  string
	log      *slog.Logger
	now      func() time.Time
	// lastAuto is when automatic last looked, so it looks once a minute
	// rather than on every heartbeat.
	lastAuto time.Time
	// The release workers are given, and when it was looked up.
	mu        sync.Mutex
	workers   release.Release
	workersAt time.Time
}

// New wires the service. running is the build's version, as build.Version
// reports it.
func New(f Feed, v Verifier, s Store, running string, log *slog.Logger) *Service {
	return &Service{feed: f, verify: v, store: s, running: running, log: log, now: time.Now}
}

// Running is this build's version.
func (s *Service) Running() string { return s.running }

/*
Check asks the feed now and records what it found.

A build that is not a tagged release — a commit, "unknown" — is not offered
anything: there is no saying whether 2.2.0 is newer than 4f51af4e9c1d, and an
updater that guessed would replace a hand-built server with whatever was
published last.
*/
func (s *Service) Check(ctx context.Context) (Check, error) {
	c := Check{At: s.now().UTC(), Running: s.running}
	running, err := release.Parse(s.running)
	if err != nil {
		c.Failed = "This server was not built from a release, so it cannot tell which release is newer."
		return c, s.store.SaveCheck(ctx, c)
	}
	all, err := s.feed.Releases(ctx)
	if err != nil {
		s.log.Warn("could not read the release feed", "err", err)
		c.Failed = "Could not reach the release feed: " + err.Error()
		return c, s.store.SaveCheck(ctx, c)
	}
	if newest := newestAfter(all, running); newest != nil {
		c.Offer, c.Step = newest, running.StepTo(newest.Version)
		if err := s.prove(ctx, *newest); err != nil {
			c.Refused = err.Error()
		} else {
			c.Verified = true
		}
	}
	return c, s.store.SaveCheck(ctx, c)
}

// prove fetches SHA256SUMS and its signature and checks one against the other.
func (s *Service) prove(ctx context.Context, r release.Release) error {
	sums, err := s.feed.Fetch(ctx, r.Assets[release.Checksums], proofLimit)
	if err != nil {
		return fmt.Errorf("could not download %s: %w", release.Checksums, err)
	}
	bundle, err := s.feed.Fetch(ctx, r.Assets[release.Signature], proofLimit)
	if err != nil {
		return fmt.Errorf("could not download %s: %w", release.Signature, err)
	}
	return s.verify.Verify(sums, bundle, r.Version.String())
}

// newestAfter is the newest installable release newer than running. Pre-releases
// only when running one already: somebody on 2.1.0 is not offered 2.2.0-rc.1.
func newestAfter(all []release.Release, running release.Version) *release.Release {
	var best *release.Release
	for i := range all {
		r := all[i]
		if !r.Installable() || r.Version.Compare(running) <= 0 {
			continue
		}
		if r.Version.Pre != "" && running.Pre == "" {
			continue
		}
		if best == nil || r.Version.Compare(best.Version) > 0 {
			best = &all[i]
		}
	}
	return best
}

// Policy is the policy in force, or the default when nobody has chosen one.
func (s *Service) Policy(ctx context.Context) (release.Policy, error) {
	p, ok, err := s.store.UpdatePolicy(ctx)
	if err != nil || !ok {
		return release.Default(), err
	}
	return p, nil
}

// SetPolicy records a new policy, refusing one that cannot be followed.
func (s *Service) SetPolicy(ctx context.Context, p release.Policy, by string) error {
	if err := p.Check(); err != nil {
		return errors.Join(ErrInvalid, err)
	}
	if err := s.store.SetUpdatePolicy(ctx, p, by); err != nil {
		return err
	}
	return s.store.RecordUpdate(ctx, Event{ID: NewID(), At: s.now().UTC(), From: s.running,
		To: s.running, Outcome: PolicySet, By: by, Detail: p.Mode})
}

// ErrInvalid marks a request the caller can fix.
var ErrInvalid = errors.New("update: invalid")

// Status is what the Updates page shows.
func (s *Service) Status(ctx context.Context) (Status, error) {
	p, err := s.Policy(ctx)
	if err != nil {
		return Status{}, err
	}
	c, _, err := s.store.LastCheck(ctx)
	if err != nil {
		return Status{}, err
	}
	h, err := s.store.UpdateHistory(ctx, 20)
	if err != nil {
		return Status{}, err
	}
	out := Status{Running: s.running, Check: c, Policy: p, History: h, CanInstall: s.rollouts != nil}
	if s.rollouts == nil {
		return out, nil
	}
	if r, _, ok, err := s.rollouts.Rollout(ctx); err != nil {
		return Status{}, err
	} else if ok {
		out.Rollout = &r
	}
	all, err := s.rollouts.Instances(ctx)
	if err != nil {
		return Status{}, err
	}
	now := s.now()
	for _, i := range all {
		if i.Alive(now) {
			out.Servers = append(out.Servers, i)
		}
	}
	return out, nil
}

/*
Watch checks once a day until ctx ends.

Every replica runs it, and every replica asks the feed: one request a day per
server is nothing to GitHub, and electing a checker would make the answer
depend on which replica holds a lease. The first look waits a minute so a
crash-looping server does not hammer the feed once per restart.
*/
func (s *Service) Watch(ctx context.Context, every time.Duration) {
	wait := time.Minute
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = every
		if _, err := s.Check(ctx); err != nil {
			s.log.Warn("could not record an update check", "err", err)
		}
	}
}

// NewID is a random id for an event.
func NewID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
