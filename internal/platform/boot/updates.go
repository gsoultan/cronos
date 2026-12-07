// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// updatesFor wires Platform › Updates: the feed, the verifier and the store.

package boot

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/adapter/backup"
	"github.com/gsoultan/cronos/internal/adapter/release/cosign"
	"github.com/gsoultan/cronos/internal/adapter/release/feed"
	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/app/update"
	"github.com/gsoultan/cronos/internal/core/release"
	"github.com/gsoultan/cronos/internal/platform/build"
	"github.com/gsoultan/cronos/internal/platform/config"
)

// checkEvery is how often a server looks for a newer release by itself.
const checkEvery = 24 * time.Hour

// beatEvery is how often a server reports in and does its part of a rollout.
var beatEvery = 5 * time.Second

/*
updatesFor builds the update use case, and starts the daily check.

Nil without a records store, which has nowhere to keep a policy, and in a
worker's organization process, which is updated by the worker rather than by
anybody signed in to it. A key that does not parse stops the server here, like
a weak signing key does: an updater that silently fell back to trusting
something else is the failure it exists to prevent.
*/
func updatesFor(cfg config.Server, records *sqlstore.Store, log *slog.Logger) (api.Updates, func(), error) {
	if records == nil || cfg.ViewOnly {
		return nil, func() {}, nil
	}
	var verify update.Verifier
	if len(cfg.Update.Key) > 0 {
		k, err := cosign.NewKeyed(cfg.Update.Key)
		if err != nil {
			return nil, nil, err
		}
		verify = k
	} else {
		v, err := cosign.Public()
		if err != nil {
			return nil, nil, err
		}
		verify = v
	}
	var source update.Feed = feed.New(cfg.Update.Feed)
	if cfg.Update.Off() {
		source = offFeed{}
	}
	if cfg.Update.Probation > 0 {
		update.ProbationFor = cfg.Update.Probation
	}
	svc := update.New(source, verify, records, build.Version(), log)
	h := newHost(cfg.Update.State)
	svc.Installing(records, h, takes{backups(cfg, records.DB())})
	ctx, stop := context.WithCancel(context.Background())
	if !cfg.Update.Off() {
		go svc.Watch(ctx, checkEvery)
	}
	go svc.Run(ctx, beatEvery, h.state)
	return svc, stop, nil
}

// offFeed answers every check with the reason there is none.
type offFeed struct{}

func (offFeed) Releases(context.Context) ([]release.Release, error) {
	return nil, errors.New("checking is turned off on this server (CRONOS_UPDATE_FEED=off)")
}

func (offFeed) Fetch(context.Context, string, int64) ([]byte, error) {
	return nil, errors.New("checking is turned off")
}

// takes is the backup store as the rollout uses it: the path is all it keeps.
type takes struct{ b *backup.Store }

func (t takes) Ready() error { return t.b.Ready() }

func (t takes) Take(ctx context.Context, label string) (string, error) {
	f, err := t.b.Take(ctx, label)
	if err == nil {
		_ = t.b.Prune(backup.Keep)
	}
	return f.Path, err
}
