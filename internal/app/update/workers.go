// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Workers follow the platform: the release it runs is the one they install.

package update

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gsoultan/cronos/internal/core/release"
)

// workersFor is how long the answer to "which release should workers run" is
// kept: every worker asks every thirty seconds, and the feed is GitHub's API.
const workersFor = 10 * time.Minute

/*
ForWorkers is the release a worker should run: this server's own.

A worker is never ahead of the platform — its API is the platform's, and a
newer worker would ask for things this platform does not answer — and it is
moved only once no rollout is moving the platform, so it follows a release the
platform has settled on, not one a server is still on probation with. Not a
release (a commit), or not in the feed: workers are left where they are.
*/
func (s *Service) ForWorkers(ctx context.Context) (release.Release, bool) {
	if s.rollouts != nil {
		if r, _, ok, err := s.rollouts.Rollout(ctx); err != nil || (ok && r.Phase == Running) {
			return release.Release{}, false
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.now().Sub(s.workersAt) < workersFor {
		return s.workers, s.workers.Installable()
	}
	s.workersAt = s.now()
	s.workers = release.Release{}
	own, err := release.Parse(s.running)
	if err != nil {
		return s.workers, false
	}
	all, err := s.feed.Releases(ctx)
	if err != nil {
		s.log.Warn("could not read the feed for workers", "err", err)
		return s.workers, false
	}
	for _, r := range all {
		if r.Version.Compare(own) == 0 {
			s.workers = r
		}
	}
	return s.workers, s.workers.Installable()
}

// ErrNoFile is a file the release workers are given does not have.
var ErrNoFile = errors.New("update: the release has no such file")

/*
WorkerFile fetches one file of that release for a worker that cannot reach the
feed itself — the reason a worker sits behind a firewall is the reason it
cannot reach GitHub. The platform is a courier, not a guarantor: the worker
checks the signature over SHA256SUMS itself, with its own copy of the trust
roots, so a platform that served it something else would be refused.
*/
func (s *Service) WorkerFile(ctx context.Context, name string) ([]byte, error) {
	r, ok := s.ForWorkers(ctx)
	if !ok {
		return nil, ErrNoFile
	}
	url := r.Assets[name]
	if url == "" {
		return nil, fmt.Errorf("%w: %s", ErrNoFile, name)
	}
	return s.feed.Fetch(ctx, url, archiveLimit)
}
