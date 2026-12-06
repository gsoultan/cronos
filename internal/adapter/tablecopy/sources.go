// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Sources reads and writes tables in a project's datasources, by name.

package tablecopy

import (
	"context"
	"errors"
	"fmt"

	"github.com/gsoultan/cronos/internal/core/tables"
)

// ErrNoConnection is a datasource with no connection to copy through: one
// not registered, or one read through the federation engine.
var ErrNoConnection = errors.New("tablecopy: no connection")

// Sources reads and writes tables in a project's datasources, by name, over
// the connections its reports already use — the move's port onto the
// databases.
type Sources struct {
	conns Connections
}

// NewSources wires Sources over a project's connections.
func NewSources(c Connections) *Sources { return &Sources{conns: c} }

func (s *Sources) side(p tables.Place) (Side, error) {
	db, ok := s.conns.DB(p.Source)
	if !ok {
		return Side{}, fmt.Errorf("%w: %q", ErrNoConnection, p.Source)
	}
	return Side{DB: db, Database: p.Database, Table: p.Table}, nil
}

// Describe reads the table at p.
func (s *Sources) Describe(ctx context.Context, p tables.Place) (tables.Table, error) {
	sd, err := s.side(p)
	if err != nil {
		return tables.Table{}, err
	}
	return Describe(ctx, sd.DB, sd.Database, sd.Table)
}

// Measure takes the numbers Tune needs of the table at p.
func (s *Sources) Measure(ctx context.Context, p tables.Place, t tables.Table, distinct []string,
	date string) (tables.Stats, error) {
	sd, err := s.side(p)
	if err != nil {
		return tables.Stats{}, err
	}
	return Measure(ctx, sd.DB, sd.Database, sd.Table, t, distinct, date)
}

// Make runs ddl where p is.
func (s *Sources) Make(ctx context.Context, p tables.Place, ddl []string) error {
	sd, err := s.side(p)
	if err != nil {
		return err
	}
	return Make(ctx, sd, ddl)
}

// Copy streams the table at from into the one at to.
func (s *Sources) Copy(ctx context.Context, from, to tables.Place, t tables.Table, tu tables.Tuning) (int64, error) {
	src, err := s.side(from)
	if err != nil {
		return 0, err
	}
	dst, err := s.side(to)
	if err != nil {
		return 0, err
	}
	return Copy(ctx, src, dst, t, tu, nil)
}
