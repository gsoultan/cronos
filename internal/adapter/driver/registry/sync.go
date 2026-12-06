// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Keeping spreadsheets current between reports.

package registry

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/duckdb"
)

/*
sweepEvery is how often the registry looks for spreadsheets due a read.

Not how often a sheet is read: each is read when its own refresh says, and
this is only how late after that the sweep notices — half the shortest refresh
a source may ask for.
*/
const sweepEvery = 15 * time.Second

/*
idleAfter is how long a federation no report has used keeps being refreshed.

A day, so a dashboard read every morning finds its sheet current the next
morning too; past it, a sheet nobody is reporting on stops spending Google's
quota and the NAS's attention until a report asks for it again, which reads it
then as before.
*/
const idleAfter = 24 * time.Hour

/*
sweep keeps every mounted spreadsheet current, in the background, until the
registry closes.

Neither Google nor Synology tells anybody a sheet changed — Google's push
notifications want a public HTTPS address, and Synology Office has none — so
the only way an edit reaches a report nobody is running is to look. Each sheet
is read on its own refresh, as a report would have read it, so a sheet whose
source says five minutes is read every five minutes and no more often.

Started with the first federation that holds a spreadsheet: a deployment that
reads none runs no goroutine for it.
*/
func (r *Registry) sweep() {
	tick := time.NewTicker(r.sweepEvery)
	defer tick.Stop()
	for {
		select {
		case <-r.stop:
			return
		case <-tick.C:
			r.sweepOnce()
		}
	}
}

// sweepOnce refreshes every federation with a sheet that a report has used
// within idleAfter.
func (r *Registry) sweepOnce() {
	r.fedMu.Lock()
	var due []*federation
	for _, f := range r.federations {
		if f.ready.Load() && f.fed.Sheets() && time.Since(f.used()) < idleAfter {
			due = append(due, f)
		}
	}
	r.fedMu.Unlock()
	for _, f := range due {
		ctx, cancel := context.WithTimeout(context.Background(), f.limits.Timeout())
		if err := f.fed.Fresh(ctx); err != nil {
			if errors.Is(err, duckdb.ErrStale) {
				r.log.Warn("spreadsheet serving its last copy", "dataset", f.name, "err", err)
			} else {
				r.log.Error("refreshing spreadsheet", "dataset", f.name, "err", err)
			}
		}
		cancel()
	}
}

// startSweep starts the sweep once, unless the registry has closed.
func (r *Registry) startSweep() {
	r.sweepOnceStart.Do(func() {
		r.fedMu.Lock()
		closed := r.closed
		r.fedMu.Unlock()
		if !closed {
			go r.sweep()
		}
	})
}

// lastUsed is when a report last asked a federation for its engine.
type lastUsed struct{ at atomic.Int64 }

func (l *lastUsed) touch()          { l.at.Store(time.Now().UnixNano()) }
func (l *lastUsed) used() time.Time { return time.Unix(0, l.at.Load()) }
