// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Apply starts a rollout, after checking everything that could stop one.

package update

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/gsoultan/cronos/internal/core/release"
)

// archiveLimit bounds a downloaded archive: a release is about 30 MB.
const archiveLimit = 512 << 20

// ErrBusy is a rollout already running.
var ErrBusy = errors.New("update: an update is already in progress")

// Installing gives the service what it needs to install, not only to check.
func (s *Service) Installing(r Rollouts, a Applier, b Backups) *Service {
	s.rollouts, s.apply, s.backups = r, a, b
	return s
}

/*
Apply starts moving every server to the release the last check proved.

Everything that would stop the rollout half-way is checked first, while
nothing has changed: the release still verifies, the backup can be taken, and
no other rollout is running. Order is the servers that can restart
themselves, oldest first, then those something else deploys. The server that
started it is usually first, and that is fine: the rollout is in the store,
not in its memory.
*/
func (s *Service) Apply(ctx context.Context, by, version string) (Rollout, error) {
	if s.rollouts == nil {
		return Rollout{}, errors.Join(ErrInvalid, errors.New("this server cannot install updates"))
	}
	r, err := s.prepare(ctx, version)
	if err != nil {
		return Rollout{}, err
	}
	cur, rev, ok, err := s.rollouts.Rollout(ctx)
	if err != nil {
		return Rollout{}, err
	}
	if ok && cur.Phase == Running {
		return Rollout{}, ErrBusy
	}
	out := Rollout{Target: r.Version.String(), From: s.running, By: by, Started: s.now().UTC(),
		Phase: Running, EventID: NewID()}
	if out.Steps, err = s.order(ctx); err != nil {
		return Rollout{}, err
	}
	saved, err := s.rollouts.SaveRollout(ctx, out, rev)
	if err != nil || !saved {
		return Rollout{}, errors.Join(ErrBusy, err)
	}
	_ = s.store.RecordUpdate(ctx, Event{ID: out.EventID, At: out.Started, From: out.From,
		To: out.Target, Outcome: Started, By: by})
	return out, nil
}

// prepare checks the release and the backup before anything moves.
func (s *Service) prepare(ctx context.Context, version string) (release.Release, error) {
	c, ok, err := s.store.LastCheck(ctx)
	if err != nil {
		return release.Release{}, err
	}
	if !ok || c.Offer == nil || c.Offer.Version.String() != version {
		return release.Release{}, errors.Join(ErrInvalid,
			fmt.Errorf("%s is not the release the last check found; check again", version))
	}
	// Proven again rather than trusted from the check: a day may have passed,
	// and the feed may now answer something else for the same name.
	if err := s.prove(ctx, *c.Offer); err != nil {
		return release.Release{}, errors.Join(ErrInvalid, err)
	}
	if err := s.backups.Ready(); err != nil {
		return release.Release{}, errors.Join(ErrInvalid, err)
	}
	return *c.Offer, nil
}

// order lists the living servers: self-restarting ones first, oldest first.
func (s *Service) order(ctx context.Context) ([]Step, error) {
	all, err := s.rollouts.Instances(ctx)
	if err != nil {
		return nil, err
	}
	now := s.now()
	var live []Instance
	for _, i := range all {
		if i.Alive(now) {
			live = append(live, i)
		}
	}
	sort.SliceStable(live, func(a, b int) bool {
		if (live[a].How == "in-place") != (live[b].How == "in-place") {
			return live[a].How == "in-place"
		}
		return live[a].Started.Before(live[b].Started)
	})
	steps := make([]Step, 0, len(live))
	for _, i := range live {
		st := Waiting
		if i.How != "in-place" {
			st = Deploy
		}
		steps = append(steps, Step{Instance: i.ID, Host: i.Host, How: i.How, State: st, Since: now.UTC()})
	}
	if len(steps) == 0 {
		return nil, errors.New("update: no server has reported in")
	}
	return steps, nil
}
