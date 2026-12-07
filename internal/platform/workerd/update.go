// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A worker installs the release its platform runs, through the platform.

package workerd

import (
	"context"
	"errors"
	"fmt"
	goruntime "runtime"

	"github.com/gsoultan/cronos/internal/adapter/release/cosign"
	"github.com/gsoultan/cronos/internal/core/release"
	"github.com/gsoultan/cronos/internal/platform/build"
	"github.com/gsoultan/cronos/internal/platform/config"
	"github.com/gsoultan/cronos/internal/platform/selfupdate"
)

// ErrRestart is Run's answer when it stopped to become a newer release:
// main execs itself and Launch hands over.
var ErrRestart = errors.New("workerd: restarting into the platform's release")

// Binary is the worker's file in a release archive, and Project the archive.
const (
	Binary  = "cronos-worker"
	Project = "cronos"
)

// Layout is where a worker stages releases: under its own directory.
func Layout(dir string) selfupdate.Layout { return selfupdate.In(dir) }

/*
follow moves this worker to the release the platform names, when it is newer.

Never past the platform, never to something it cannot prove: the files come
through the platform, which a worker behind a firewall can reach when it cannot
reach GitHub, but the signature over SHA256SUMS is checked here, against the
roots compiled into this binary (or CRONOS_UPDATE_KEY for a mirror) — the
platform is a courier. A worker in a container is replaced by whoever deployed
it, and only says it is behind. A release that failed here once is not tried
again until the platform names a newer one.

It returns true when it staged the release and the worker should restart.
*/
func (w *Worker) follow(ctx context.Context, target string) (bool, error) {
	want, err := release.Parse(target)
	if err != nil {
		return false, nil
	}
	own, err := release.Parse(build.Version())
	if err != nil || want.Compare(own) <= 0 {
		return false, nil
	}
	l := Layout(w.cfg.Dir)
	if _, failed := l.Failed(want.String()); failed {
		return false, nil
	}
	if how := selfupdate.How(w.cfg.Dir); how != selfupdate.InPlace {
		if !w.saidBehind {
			w.log.Warn("the platform runs a newer release; redeploy this worker with it", "release", target, "how", how)
			w.saidBehind = true
		}
		return false, nil
	}
	verify, err := w.verifier()
	if err != nil {
		return false, err
	}
	sums, err := w.link.ReleaseFile(ctx, release.Checksums)
	if err != nil {
		return false, err
	}
	bundle, err := w.link.ReleaseFile(ctx, release.Signature)
	if err != nil {
		return false, err
	}
	if err := verify.Verify(sums, bundle, want.String()); err != nil {
		return false, err
	}
	name := release.Release{Version: want}.Archive(Project, goruntime.GOOS, goruntime.GOARCH)
	archive, err := w.link.ReleaseFile(ctx, name)
	if err != nil {
		return false, err
	}
	l.Forget(want.String())
	if err := l.Stage(ctx, want.String(), Binary, name, archive, sums); err != nil {
		return false, err
	}
	if err := l.SetCurrent(want.String()); err != nil {
		return false, err
	}
	w.log.Info("staged the platform's release; restarting into it", "release", want.String())
	return true, nil
}

type verifier interface {
	Verify(sums, bundle []byte, tag string) error
}

func (w *Worker) verifier() (verifier, error) {
	if key := config.UpdateKey(); len(key) > 0 {
		k, err := cosign.NewKeyed(key)
		if err != nil {
			return nil, fmt.Errorf("CRONOS_UPDATE_KEY: %w", err)
		}
		return k, nil
	}
	return cosign.Public()
}
