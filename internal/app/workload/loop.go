// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Run flushes a Recorder every minute and prunes old rollups once an hour.

package workload

import (
	"context"
	"time"
)

// FlushEvery is how often recorded rollups reach the store.
const FlushEvery = time.Minute

// Run flushes every minute and prunes once an hour, until ctx ends — and then
// flushes once more, so a clean shutdown loses nothing.
func (r *Recorder) Run(ctx context.Context) {
	flush := time.NewTicker(FlushEvery)
	defer flush.Stop()
	prune := time.NewTicker(time.Hour)
	defer prune.Stop()
	for {
		select {
		case <-ctx.Done():
			last, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			r.flushLogged(last)
			cancel()
			return
		case <-flush.C:
			r.flushLogged(ctx)
		case <-prune.C:
			r.pruneLogged(ctx)
		}
	}
}

func (r *Recorder) flushLogged(ctx context.Context) {
	if err := r.Flush(ctx); err != nil {
		r.log.Warn("workload: flush failed, kept for the next one", "err", err)
	}
}

func (r *Recorder) pruneLogged(ctx context.Context) {
	n, err := r.store.PruneWorkload(ctx, r.now().Add(-Retain))
	if err != nil {
		r.log.Warn("workload: prune failed", "err", err)
		return
	}
	plans, err := r.store.PrunePlans(ctx, r.now().Add(-Retain))
	if err != nil {
		r.log.Warn("workload: pruning plans failed", "err", err)
	}
	if _, err := r.store.PruneApplied(ctx, r.now().Add(-Retain)); err != nil {
		r.log.Warn("workload: pruning applied fixes failed", "err", err)
	}
	if n > 0 || plans > 0 {
		r.log.Info("workload: pruned", "rollups", n, "plans", plans)
	}
}
