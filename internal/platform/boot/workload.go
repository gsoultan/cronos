// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Recording what report queries cost, where there is a store to keep it in.

package boot

import (
	"context"
	"log/slog"

	"github.com/gsoultan/cronos/internal/adapter/api"
	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	appwl "github.com/gsoultan/cronos/internal/app/workload"
)

/*
recording starts the recorder every project's queries are timed into, and
returns a stop that flushes what it holds before the process exits.

Only with a database store: a deployment reading definitions from a directory
has nowhere to keep a month of rollups, and an in-memory history that empties
on every restart would show a performance page that is wrong in a way nobody
could tell.
*/
func recording(records *sqlstore.Store, log *slog.Logger) (*appwl.Recorder, func()) {
	if records == nil {
		return nil, func() {}
	}
	rec := appwl.NewRecorder(records, log)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		rec.Run(ctx)
	}()
	return rec, func() {
		cancel()
		<-done
	}
}

// workloadReader is what the performance pages read, or nil with no store —
// which leaves the route unmounted rather than answering empty. An interface
// nil, not a nil *Service inside one, which the server would take for a
// reader and mount.
func workloadReader(records *sqlstore.Store) api.Workload {
	if records == nil {
		return nil
	}
	return appwl.NewService(records)
}
