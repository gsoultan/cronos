// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// One project's datasources, and which of them answers a dataset.

package boot

import (
	"context"
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/app/run"
	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/definition"
)

/*
One project's datasources, and which of them answers a dataset.

A thin thing on purpose: the registry does the work, and this exists only to
hold the one rule the registry has no opinion about — that a deployment with no
sources at all reads the configured database, and a deployment with any source
reads the registry, so naming a source that is not there is an error rather
than a silent read of the development database.

That rule used to be expressed by building one or the other at startup, which
made it permanent: a deployment that booted without sources answered every
dataset from CRONOS_DSN for the life of the process, however many warehouses
were connected afterwards.
*/
type sources struct {
	registry *registry.Registry
	// configured is CRONOS_DSN, and nil unless the deployment started with no
	// sources defined. Nil is not "no fallback available" by accident: a
	// deployment that defined sources at startup never opened this pool, and
	// falling back to one it did not open is a connection nobody configured.
	configured run.Engines

	// sink is where every query this project runs is timed into, and where
	// says whose it is. Nil sink leaves executors as they are.
	sink   appwl.Sink
	where  appwl.Where
	driver string
	// dsn is the configured database's, read only to name where it is.
	dsn string
}

// timeInto times every query this project runs into sink. driver and dsn
// are the configured database's, for the development path.
func (s *sources) timeInto(sink appwl.Sink, where appwl.Where, driver, dsn string) {
	s.sink, s.where, s.driver, s.dsn = sink, where, driver, dsn
}

/*
location names the physical database a source, as describe named it, reads:
driver, host and database, never credentials. Empty for a federation, which
reads several, and for a source whose address is a secret, which is not read
just to compare two of them.
*/
func (s *sources) location(source string) string {
	switch {
	case source == "default":
		return registry.Locate(s.driver, s.dsn)
	case strings.Contains(source, "+"):
		return ""
	}
	return s.registry.Location(source)
}

/*
Engine resolves the engine for a dataset.

The registry, unless nothing is registered at all. Empty is asked per call and
not remembered, because the whole point is that the answer changes the moment
somebody connects their first source.
*/
func (s *sources) Engine(ctx context.Context, ds definition.Dataset) (run.Engine, error) {
	configured := s.configured != nil && s.registry.Empty()
	var e run.Engine
	var err error
	if configured {
		e, err = s.configured.Engine(ctx, ds)
	} else {
		e, err = s.registry.Engine(ctx, ds)
	}
	if err != nil || s.sink == nil {
		return e, err
	}
	source, driver := s.describe(ds, configured)
	e.Executor = appwl.Wrap(planReading(e.Executor, driver), s.sink, s.where, source, driver)
	return e, nil
}

// describe names what answered a dataset: its one source and that source's
// driver, the sources it federates joined with "+", or the configured
// database on the development path.
func (s *sources) describe(ds definition.Dataset, configured bool) (string, string) {
	if configured {
		return "default", s.driver
	}
	if len(ds.Sources) == 1 {
		return ds.Sources[0].Ref, s.registry.Driver(ds.Sources[0].Ref)
	}
	refs := make([]string, 0, len(ds.Sources))
	for _, r := range ds.Sources {
		refs = append(refs, r.Ref)
	}
	return strings.Join(refs, "+"), "duckdb"
}

// mayChange says a source, as describe named it, allows schema changes. The
// configured database and a federation never do: neither has a definition
// to say so in.
func (s *sources) mayChange(source string) bool {
	return source != "default" && !strings.Contains(source, "+") && s.registry.MayChange(source)
}

// change runs a fix's statement on a source that allows it.
func (s *sources) change(ctx context.Context, source, statement string) error {
	if !s.mayChange(source) {
		return fmt.Errorf("%s does not allow schema changes", source)
	}
	return s.registry.Change(ctx, source, statement)
}

/*
probes is what answers "is this source there", for the test endpoint, the
readiness checks and the pool metrics.

The registry itself rather than this wrapper, so all three read the live map:
a source connected this afternoon is testable, probed and counted without a
restart, which is the half of adopting one that is easy to leave out.
*/
func (s *sources) probes() *registry.Registry { return s.registry }
