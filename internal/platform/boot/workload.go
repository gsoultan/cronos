// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Recording what report queries cost, where there is a store to keep it in.

package boot

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/adapter/driver/explain"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/app/run"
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
func recording(records *sqlstore.Store, slow time.Duration, log *slog.Logger) (*appwl.Recorder, func()) {
	if records == nil {
		return nil, func() {}
	}
	rec := appwl.NewRecorder(records, log)
	ins := appwl.NewInspections(records, slow, log)
	rec.Inspect(ins)
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); rec.Run(ctx) }()
	go func() { defer wg.Done(); ins.Run(ctx) }()
	return rec, func() {
		cancel()
		wg.Wait()
	}
}

// planReading lets an executor over a database whose plans Cronos can read
// say how it ran a query. Others are returned as they are.
func planReading(ex run.Executor, driver string) run.Executor {
	plain, ok := ex.(*sqldriver.Executor)
	if !ok {
		return ex
	}
	r, ok := explain.For(driver)
	if !ok {
		return ex
	}
	return plain.Inspecting(r)
}

// planReader is what the performance pages read plans from, or nil with no
// store, for the same reason as workloadReader.
func planReader(records *sqlstore.Store) api.Plans {
	if records == nil {
		return nil
	}
	return appwl.NewService(records)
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

// adviser is what the performance pages read recommendations from and make
// fixes through, or nil with no store, for the same reason as workloadReader.
// where locates and changes the databases behind each project's sources;
// recorder measures a fix after it is made.
func adviser(records *sqlstore.Store, where locations, recorder *appwl.Recorder) *appwl.Service {
	if records == nil {
		return nil
	}
	svc := appwl.NewService(records).Locating(where).Timing(where)
	if recorder != nil {
		svc.Changing(where, recorder)
	}
	return svc
}

// advising and fixing are adviser as the API's two interfaces, nil as nil.
func advising(svc *appwl.Service) api.Advisor {
	if svc == nil {
		return nil
	}
	return svc
}

func fixing(svc *appwl.Service) api.Fixes {
	if svc == nil {
		return nil
	}
	return svc
}

// speeding is adviser as a report's Speed tab reads it, nil as nil.
func speeding(svc *appwl.Service) api.Speeds {
	if svc == nil {
		return nil
	}
	return svc
}

// recommending is adviser as the explain route finds a recommendation.
func recommending(svc *appwl.Service) api.Recommending {
	if svc == nil {
		return nil
	}
	return svc
}

// advises is the model that explains reports, where it also explains
// recommendations, which this build's always does.
func advises(e api.Explaining) api.Advising {
	a, _ := e.(api.Advising)
	return a
}
