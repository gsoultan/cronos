// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Mounting spreadsheets as schemas, and refreshing them.

//go:build duckdb

package duckdb

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// retry is how soon a spreadsheet that failed to refresh is asked again: soon
// enough that an outage ends in reports quickly, not so soon that a spent
// quota is spent again by every report in the queue.
const retry = time.Minute

// sheetMount is one spreadsheet held as a schema of tables.
type sheetMount struct {
	name    string
	reader  SheetReader
	every   time.Duration
	maxRows int

	mu   sync.Mutex
	next time.Time
}

/*
MountSheet reads a spreadsheet now and holds each of its tabs as a table, in a
schema named for the mount: `budget."Q1 Sales"`.

A schema rather than one table, because a spreadsheet is several: the orders on
one tab and the regions they join to on the next, and a source per tab would be
a credential per tab to seal and rotate.

Read now rather than at the first query, so a spreadsheet that cannot be read
fails the federation's open with its own reason — unshared, missing — rather
than a report failing later on a table that does not exist.
*/
func (f *Federation) MountSheet(ctx context.Context, name string, r SheetReader,
	every time.Duration, maxRows int) error {
	if !MountName(name) {
		return fmt.Errorf("duckdb: %q is not a mount name", name)
	}
	m := &sheetMount{name: name, reader: r, every: every, maxRows: maxRows}
	if err := f.load(ctx, m); err != nil {
		return err
	}
	f.sheets = append(f.sheets, m)
	return nil
}

// Sheets says whether the federation holds a spreadsheet, and so has anything
// for Fresh to do.
func (f *Federation) Sheets() bool { return len(f.sheets) > 0 }

/*
Fresh reads again every spreadsheet whose copy is older than its refresh.

Called before a report runs, so the first report after a quiet hour reads the
sheet as it is now; and by the registry's sweep, so a sheet somebody edits
reaches the reports that read it without waiting for one of them to run.

A sheet that cannot be read keeps its last copy and is asked again in a
minute; the error says which, wrapped in ErrStale, for the caller to log.
*/
func (f *Federation) Fresh(ctx context.Context) error {
	var stale []error
	for _, m := range f.sheets {
		if err := f.refresh(ctx, m); err != nil {
			stale = append(stale, err)
		}
	}
	if len(stale) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrStale, errors.Join(stale...))
}

// refresh reloads one sheet when it is due. The sheet's lock is held across
// the read, so concurrent reports wait for one read rather than each making
// their own.
func (f *Federation) refresh(ctx context.Context, m *sheetMount) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if time.Now().Before(m.next) {
		return nil
	}
	if err := f.load(ctx, m); err != nil {
		m.next = time.Now().Add(min(retry, m.every))
		return err
	}
	return nil
}

// load reads the spreadsheet and replaces its tables. Called with m.mu held,
// or before m is shared.
func (f *Federation) load(ctx context.Context, m *sheetMount) error {
	tabs, err := m.reader.Tabs(ctx)
	if err != nil {
		return fmt.Errorf("duckdb: reading %q: %w", m.name, err)
	}
	f.loading.Lock()
	defer f.loading.Unlock()
	if err := replace(ctx, f.db, m.name, tabs, m.maxRows); err != nil {
		return fmt.Errorf("duckdb: holding %q: %w", m.name, err)
	}
	m.next = time.Now().Add(m.every)
	return nil
}
