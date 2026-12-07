// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Automatic starts the rollout the Owner's policy asks for, inside its window.

package update

import (
	"context"
	"errors"
	"time"

	"github.com/gsoultan/cronos/internal/core/release"
)

// Automatic is who a rollout the policy started is by.
const Automatic = "automatic"

// freshFor is how old a check may be when the window opens before it is
// asked again: the daily check may have run at noon, and a release published
// since would wait a day for nothing.
const freshFor = 6 * time.Hour

/*
automatic starts a rollout when the window is open and the policy installs
the release the last check proved.

Never a release a rollout already stopped on: it failed once on this
deployment, and trying again by itself every night would restart a server
every night. Somebody presses Install for that. Every server asks; the
rollout's compare-and-swap lets exactly one start it.
*/
func (s *Service) automatic(ctx context.Context) error {
	now := s.now()
	if now.Sub(s.lastAuto) < time.Minute {
		return nil
	}
	s.lastAuto = now
	p, err := s.Policy(ctx)
	if err != nil || p.Mode == release.Manual || !p.Open(now) {
		return err
	}
	running, err := release.Parse(s.running)
	if err != nil {
		return nil
	}
	c, ok, err := s.store.LastCheck(ctx)
	if err != nil {
		return err
	}
	if !ok || now.Sub(c.At) > freshFor {
		if c, err = s.Check(ctx); err != nil {
			return err
		}
	}
	if c.Offer == nil || !c.Verified || !p.Installs(running, c.Offer.Version) {
		return nil
	}
	target := c.Offer.Version.String()
	if r, _, ok, err := s.rollouts.Rollout(ctx); err != nil {
		return err
	} else if ok && (r.Phase == Running || (r.Phase == Halted && same(r.Target, target))) {
		return nil
	}
	s.log.Info("starting the update the policy installs", "target", target, "mode", p.Mode)
	if _, err := s.Apply(ctx, Automatic, target); err != nil && !errors.Is(err, ErrBusy) {
		return err
	}
	return nil
}
