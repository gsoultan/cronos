// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tick is one server's part of a rollout, run every few seconds.

package update

import (
	"context"
	"fmt"
	"time"

	"github.com/gsoultan/cronos/internal/core/release"
)

// How long a server has to come back healthy before its step fails.
var stepTimeout = 10 * time.Minute

// ProbationFor is how long a new build must stay up before it counts as
// healthy and the next server goes. Variable so a live check can shorten it.
var ProbationFor = 2 * time.Minute

/*
Run beats and ticks until ctx ends.

Every server runs it. The heartbeat is the only way the others learn this one
exists, which version it is and whether it is healthy; the tick is how it does
its part of a rollout.
*/
func (s *Service) Run(ctx context.Context, every time.Duration, state func() (string, string)) {
	for {
		self := s.apply.Self()
		self.Seen = s.now().UTC()
		self.State, self.Detail = state()
		if err := s.rollouts.Heartbeat(ctx, self); err != nil {
			s.log.Warn("could not record this server's heartbeat", "err", err)
		}
		if err := s.automatic(ctx); err != nil {
			s.log.Warn("automatic update", "err", err)
		}
		if err := s.Tick(ctx); err != nil {
			s.log.Warn("update rollout", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// Tick advances the rollout by at most one step.
func (s *Service) Tick(ctx context.Context) error {
	r, rev, ok, err := s.rollouts.Rollout(ctx)
	if err != nil || !ok || r.Phase != Running {
		return err
	}
	i := r.next()
	if i < 0 {
		return s.finish(ctx, r, rev, Finished, "")
	}
	step := r.Steps[i]
	servers, err := s.byID(ctx)
	if err != nil {
		return err
	}
	srv, seen := servers[step.Instance]
	switch {
	case step.State == Waiting && step.Instance == s.apply.Self().ID:
		return s.takeTurn(ctx, r, rev, i)
	case step.State == Waiting && (!seen || !srv.Alive(s.now())):
		return s.mark(ctx, r, rev, i, Skipped, "stopped reporting before its turn")
	case step.State == Updating || step.State == Deploy:
		return s.watch(ctx, r, rev, i, srv, seen)
	}
	return nil
}

// watch decides whether the server being moved has come back.
func (s *Service) watch(ctx context.Context, r Rollout, rev int64, i int, srv Instance, seen bool) error {
	step := r.Steps[i]
	switch {
	case seen && srv.State == Returned:
		r.Steps[i].State, r.Steps[i].Detail = Broken, srv.Detail
		return s.finish(ctx, r, rev, Halted, fmt.Sprintf("%s went back to %s: %s", step.Host, srv.Version, srv.Detail))
	case seen && same(srv.Version, r.Target) && srv.State == Serving && srv.Alive(s.now()):
		return s.mark(ctx, r, rev, i, Healthy, "")
	case step.State == Updating && s.now().Sub(step.Since) > stepTimeout:
		r.Steps[i].State = Broken
		return s.finish(ctx, r, rev, Halted, step.Host+" did not come back on "+r.Target+" in time")
	}
	return nil
}

/*
takeTurn is this server's go: back up if nobody has, download, check, stage,
and restart into it.

The step is claimed first, so a second tick on this server — or a replica
racing it — does not start a second download. A failure before the restart
leaves this server as it was and halts the rollout with the reason.
*/
func (s *Service) takeTurn(ctx context.Context, r Rollout, rev int64, i int) error {
	r.Steps[i].State, r.Steps[i].Since = Updating, s.now().UTC()
	saved, err := s.rollouts.SaveRollout(ctx, r, rev)
	if err != nil || !saved {
		return err
	}
	rev++
	if r.Backup == "" {
		if r.Backup, err = s.backups.Take(ctx, "before-"+r.Target); err != nil {
			return s.halt(ctx, r, rev, i, "could not back up the store: "+err.Error())
		}
	}
	if err := s.stage(ctx, r.Target); err != nil {
		return s.halt(ctx, r, rev, i, err.Error())
	}
	if saved, err := s.rollouts.SaveRollout(ctx, r, rev); err != nil || !saved {
		return fmt.Errorf("could not record the backup: %v", err)
	}
	s.log.Info("restarting into the new release", "target", r.Target, "backup", r.Backup)
	s.apply.Restart(r.Backup)
	return nil
}

// stage downloads this server's archive, checks it and puts it in place.
func (s *Service) stage(ctx context.Context, target string) error {
	c, _, err := s.store.LastCheck(ctx)
	if err != nil || c.Offer == nil || c.Offer.Version.String() != target {
		return fmt.Errorf("the release %s is no longer the one offered", target)
	}
	rel := *c.Offer
	sums, err := s.feed.Fetch(ctx, rel.Assets[release.Checksums], proofLimit)
	if err != nil {
		return err
	}
	bundle, err := s.feed.Fetch(ctx, rel.Assets[release.Signature], proofLimit)
	if err != nil {
		return err
	}
	if err := s.verify.Verify(sums, bundle, target); err != nil {
		return err
	}
	name, _ := s.apply.Archive(target)
	url := rel.Assets[name]
	if url == "" {
		return fmt.Errorf("the release has no %s for this server", name)
	}
	data, err := s.feed.Fetch(ctx, url, archiveLimit)
	if err != nil {
		return err
	}
	return s.apply.Stage(ctx, target, name, data, sums)
}

func (s *Service) mark(ctx context.Context, r Rollout, rev int64, i int, state, detail string) error {
	r.Steps[i].State, r.Steps[i].Detail, r.Steps[i].Since = state, detail, s.now().UTC()
	_, err := s.rollouts.SaveRollout(ctx, r, rev)
	return err
}

func (s *Service) halt(ctx context.Context, r Rollout, rev int64, i int, why string) error {
	r.Steps[i].State, r.Steps[i].Detail = Broken, why
	return s.finish(ctx, r, rev, Halted, r.Steps[i].Host+": "+why)
}

// finish ends the rollout once, and records how.
func (s *Service) finish(ctx context.Context, r Rollout, rev int64, phase, detail string) error {
	r.Phase, r.Detail = phase, detail
	saved, err := s.rollouts.SaveRollout(ctx, r, rev)
	if err != nil || !saved {
		return err
	}
	outcome := Done
	if phase == Halted {
		outcome = Failed
	}
	return s.store.RecordUpdate(ctx, Event{ID: NewID(), At: s.now().UTC(), From: r.From,
		To: r.Target, Outcome: outcome, By: r.By, Detail: detail})
}

func (s *Service) byID(ctx context.Context) (map[string]Instance, error) {
	all, err := s.rollouts.Instances(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]Instance, len(all))
	for _, i := range all {
		out[i.ID] = i
	}
	return out, nil
}

// same compares two versions as releases: a build stamps "2.2.0", a tag
// says "v2.2.0".
func same(a, b string) bool {
	x, err1 := release.Parse(a)
	y, err2 := release.Parse(b)
	return err1 == nil && err2 == nil && x.Compare(y) == 0
}
