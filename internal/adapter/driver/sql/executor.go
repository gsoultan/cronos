// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Executor runs plans against one database.

package sql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/query"
)

// Executor runs plans against one database.
type Executor struct {
	db *sql.DB
	// MaxRows bounds what a single query may return. Zero means
	// definition.DefaultMaxRows.
	//
	// The datasource's own limit, not a global: somebody else operates that
	// database and decided what a reasonable answer from it looks like.
	MaxRows int
	// Timeout bounds a single statement. Zero means DefaultTimeout.
	//
	// Never unbounded: a report is a query someone wrote against a database
	// someone else operates, and the failure mode of an unbounded one is a
	// connection pool held by a statement nobody is waiting for any more.
	Timeout time.Duration
}

// DefaultTimeout is long enough for a real analytical query and short enough
// that a runaway one fails a request rather than a shift.
const DefaultTimeout = 30 * time.Second

// NewExecutor returns an Executor over db.
func NewExecutor(db *sql.DB) *Executor { return &Executor{db: db} }

// WithLimits applies a datasource's own bounds.
func (e *Executor) WithLimits(l definition.Limits) *Executor {
	return &Executor{db: e.db, MaxRows: l.Rows(), Timeout: l.Timeout()}
}

// Execute runs p.
//
// It takes a query.Plan, which is the guarantee: the SQL inside one is
// unexported and only the builder sets it, so nothing can reach this method
// with a statement that skipped row scope.
func (e *Executor) Execute(ctx context.Context, p query.Plan) (run.Rows, error) {
	if p.Empty() {
		// The zero Plan. Refusing beats sending an empty statement and
		// reporting whatever the driver says about it.
		return nil, fmt.Errorf("sql: refusing to execute an uncompiled plan")
	}
	return e.run(ctx, p.SQL(), p.Args())
}

/*
Relayed runs a statement the platform compiled, for a worker that reaches this
database when the platform cannot.

A string rather than a Plan, and the one place one is accepted: the statement
was built by the platform's builder from a published dataset, row scope
included, and reached this process over the worker's authenticated link to its
own platform. It runs under exactly the limits a local Plan does.
*/
func (e *Executor) Relayed(ctx context.Context, statement string, args []any) (run.Rows, error) {
	if statement == "" {
		return nil, fmt.Errorf("sql: refusing to execute an empty relayed statement")
	}
	return e.run(ctx, statement, args)
}

func (e *Executor) run(ctx context.Context, statement string, args []any) (run.Rows, error) {
	timeout := e.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)

	rows, err := e.db.QueryContext(ctx, statement, args...)
	if err != nil {
		cancel()
		return nil, err
	}
	limit := e.MaxRows
	if limit <= 0 {
		limit = definition.DefaultMaxRows
	}
	// The context outlives this call because the caller reads from rows, so
	// cancellation is tied to closing them rather than to returning.
	return &capped{Rows: &cancelling{Rows: rows, cancel: cancel}, limit: limit}, nil
}

// cancelling releases the statement's context when the caller is finished.
//
// Without it the timeout keeps a timer and a context alive per query until it
// fires, which on a busy instance is a slow leak that looks like memory growth
// with no owner.
type cancelling struct {
	*sql.Rows
	cancel context.CancelFunc
}

func (c *cancelling) Close() error {
	err := c.Rows.Close()
	c.cancel()
	return err
}

/*
Verify proves the database will accept the statement, without running it.

Prepared and discarded. A prepare parses, resolves every name and resolves
every type — which is the whole class of failure that compiling a block cannot
see: a column the dataset declares and the warehouse does not have, a
permission the connection lacks, and a date grain over a column stored as text,
which works on SQLite and MySQL and is a type error on Postgres.

Cheap enough to do at publish. It does no work on the data, touches no rows and
holds no lock — the alternative to a millisecond here is finding out at six in
the morning in the middle of a burst, with the driver's own words for it.
*/
func (e *Executor) Verify(ctx context.Context, p query.Plan) error {
	if p.Empty() {
		return fmt.Errorf("sql: refusing to verify an uncompiled plan")
	}

	timeout := e.Timeout
	if timeout <= 0 {
		timeout = definition.DefaultStatementTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	stmt, err := e.db.PrepareContext(ctx, p.SQL())
	if err != nil {
		return err
	}
	return stmt.Close()
}
