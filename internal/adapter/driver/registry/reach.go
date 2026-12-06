// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// reach is how a registry answers for a source only a worker can reach, and
// how the worker that can reach it answers for the platform.

package registry

import (
	"context"
	"errors"
	"fmt"
	"time"

	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
)

// ErrUnreachable means a source is reached through a worker this process
// cannot ask.
var ErrUnreachable = errors.New("registry: source is reached through a worker")

// ErrRelayedJoin means a dataset joins a source reached through a worker with
// another source, which no one place can do.
var ErrRelayedJoin = errors.New("registry: a source reached through a worker cannot be joined")

// Remote answers for a source this process cannot open: a worker that can.
type Remote interface {
	run.Executor
	Probe(ctx context.Context) (time.Duration, error)
}

// Relay makes the Remote for a source pinned to a worker.
type Relay func(def definition.DataSource) Remote

// Option configures a registry at New.
type Option func(*Registry)

/*
Reaching says which worker this process is, and how to ask a worker for a
source it cannot reach.

The platform is no worker and has a relay: every source naming a worker is
answered through it. A worker is itself and has none: a source naming it is
opened here, and one naming another worker is unavailable, said by name.
*/
func Reaching(self string, relay Relay) Option {
	return func(r *Registry) {
		r.self, r.relay = self, relay
	}
}

// pinned reports whether a definition is answered somewhere else.
func (r *Registry) pinned(def definition.DataSource) bool {
	return def.Worker != "" && def.Worker != r.self
}

// relayed is a source answered by the worker that reaches it.
func (r *Registry) relayed(def definition.DataSource) (*source, error) {
	if r.relay == nil {
		return nil, fmt.Errorf("%w: datasource %q is reached through worker %q, which serves it",
			ErrUnreachable, def.Name, def.Worker)
	}
	dialect, err := dialectFor(def.Driver)
	if err != nil {
		return nil, fmt.Errorf("datasource %q: %w", def.Name, err)
	}
	return &source{def: def, dialect: dialect, remote: r.relay(def)}, nil
}

// remote is a source's Remote, when it has one.
func (r *Registry) remote(name string) (Remote, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.sources[name]
	if !ok || s.remote == nil {
		return nil, false
	}
	return s.remote, true
}

/*
Answer runs a statement the platform compiled, against a source this worker
reaches, under that source's own limits.

Only for a source that names this worker. Any other — one the platform can
open itself, or one that belongs to another worker — is refused, so a worker
runs nothing for the platform it was not set up to run.
*/
func (r *Registry) Answer(ctx context.Context, name, statement string, args []any) (run.Rows, error) {
	r.mu.RLock()
	s, ok := r.sources[name]
	r.mu.RUnlock()
	switch {
	case !ok:
		return nil, fmt.Errorf("%w: %q", ErrUnknownSource, name)
	case r.self == "" || s.def.Worker != r.self || s.db == nil:
		return nil, fmt.Errorf("%w: %q is not reached through this worker", ErrUnreachable, name)
	}
	rows, err := sqldriver.NewExecutor(s.db).WithLimits(s.def.Limits).Relayed(ctx, statement, args)
	if err != nil {
		// Going back to the platform, and from there to whoever pressed
		// preview: the driver's sentence without the password in it.
		return nil, r.redacted(name, err)
	}
	return rows, nil
}

// Answers reports whether this worker answers for a source.
func (r *Registry) Answers(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.sources[name]
	return ok && r.self != "" && s.def.Worker == r.self && s.db != nil
}
