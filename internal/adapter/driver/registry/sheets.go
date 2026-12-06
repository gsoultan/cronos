// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Spreadsheet sources: readers, mounting, refresh and probing.

package registry

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/duckdb"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/google"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/synology"
	"github.com/gsoultan/cronos/internal/core/definition"
)

/*
UseGoogle sets how every Google Sheets source reaches Google.

The operator's setting, applied before the registry serves: where the API is
decides where an access token is sent, which is not something a datasource
definition is trusted to choose.
*/
func (r *Registry) UseGoogle(opt google.Options) {
	r.fedMu.Lock()
	defer r.fedMu.Unlock()
	r.google = opt
}

// sheetReader is the client that reads a spreadsheet source.
func (r *Registry) sheetReader(def definition.DataSource) (duckdb.SheetReader, error) {
	switch def.Driver {
	case definition.DriverGoogleSheets:
		return google.New(def, r.googleOptions())
	case definition.DriverSynologyOffice:
		return synology.Open(def, nil)
	}
	return nil, fmt.Errorf("no spreadsheet reader for driver %q", def.Driver)
}

func (r *Registry) googleOptions() google.Options {
	r.fedMu.Lock()
	defer r.fedMu.Unlock()
	return r.google
}

/*
open mounts a dataset's sources: databases and object stores through
duckdb.Open, then each spreadsheet read into it as tables.

A client per spreadsheet per federation, so the access token it caches lives
exactly as long as the tables it was used to fill.
*/
func (r *Registry) open(ctx context.Context, mounts map[string]definition.DataSource) (
	*duckdb.Federation, error) {

	attached := map[string]definition.DataSource{}
	sheets := map[string]definition.DataSource{}
	for name, def := range mounts {
		if def.Sheet() {
			sheets[name] = def
		} else {
			attached[name] = def
		}
	}
	fed, err := duckdb.Open(ctx, attached)
	if err != nil {
		return nil, err
	}
	for name, def := range sheets {
		reader, err := r.sheetReader(def)
		if err == nil {
			err = fed.MountSheet(ctx, name, reader, def.RefreshEvery(), def.Limits.Rows())
			if err != nil {
				closeReader(reader)
			}
		}
		if err != nil {
			fed.Close()
			return nil, fmt.Errorf("spreadsheet %q: %w", def.Name, err)
		}
	}
	return fed, nil
}

/*
fresh brings a federation's spreadsheets up to date before a report reads it.

A sheet that could not be read again is logged and its last copy served: a
spreadsheet that answered five minutes ago is a better answer than an error for
the length of somebody else's outage, and the log says how old it is getting.
*/
func (r *Registry) fresh(ctx context.Context, ds definition.Dataset, fed *duckdb.Federation) {
	if err := fed.Fresh(ctx); err != nil {
		if errors.Is(err, duckdb.ErrStale) {
			r.log.Warn("spreadsheet serving its last copy", "dataset", ds.Name, "err", err)
			return
		}
		r.log.Error("refreshing spreadsheet", "dataset", ds.Name, "err", err)
	}
}

// sheet is the named source when it is a spreadsheet.
func (r *Registry) sheet(name string) (definition.DataSource, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.sources[name]
	if !ok || !s.def.Sheet() {
		return definition.DataSource{}, false
	}
	return s.def, true
}

/*
probeSheet reads the spreadsheet, which is the only question worth asking it.

Reading every cell rather than asking for the title, because what fails is
rarely the sign-in: it is a sheet nobody shared with the account, and the title
of one that was shared proves nothing about the cells.
*/
func (r *Registry) probeSheet(ctx context.Context, def definition.DataSource) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	started := time.Now()
	reader, err := r.sheetReader(def)
	if err == nil {
		_, err = reader.Tabs(ctx)
		closeReader(reader)
	}
	return time.Since(started), err
}

// closeReader signs a reader out where it holds a session open — Synology's
// does, on the NAS — and does nothing where it does not.
func closeReader(r duckdb.SheetReader) {
	if c, ok := r.(io.Closer); ok {
		_ = c.Close()
	}
}
