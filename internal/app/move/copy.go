// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Copy creates one table in the target and streams its rows across.

package move

import (
	"context"
	"fmt"

	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/tables"
)

/*
Copy creates one planned table in the target, kept as tu says, and streams
the source's rows into it. A table already there is written into instead,
by upsert where it has a key, so a copy can be run again to catch up.

The table's shape is read from the source again rather than taken from the
plan: a person edits a tuning, not which columns a table has.
*/
func (s *Service) Copy(ctx context.Context, pr principal.Principal, from, to, table, target string,
	tu tables.Tuning) (Copied, error) {
	p, err := s.ends(pr, from, to)
	if err != nil {
		return Copied{}, err
	}
	src := tables.Place{Source: from, Database: p.FromDatabase, Table: table}
	dst := tables.Place{Source: to, Database: p.ToDatabase, Table: target}
	t, err := s.databases.Describe(ctx, src)
	if err != nil {
		return Copied{}, err
	}
	if err := tables.Check(t, tu); err != nil {
		return Copied{}, fmt.Errorf("%w: %v", ErrRefused, err)
	}
	out := Copied{Table: target}
	if _, err := s.databases.Describe(ctx, dst); err != nil {
		if err := s.create(ctx, src, dst, t, tu); err != nil {
			return out, err
		}
		out.Created = true
	}
	out.Rows, err = s.databases.Copy(ctx, src, dst, t, tu)
	return out, err
}

// create makes the target table. The source is measured again for what the
// DDL sizes by — text lengths, the months to partition.
func (s *Service) create(ctx context.Context, src, dst tables.Place, t tables.Table, tu tables.Tuning) error {
	var date string
	if tu.Partition != "" {
		date = tu.Partition
	}
	st, err := s.databases.Measure(ctx, src, t, nil, date)
	if err != nil {
		return err
	}
	ddl, err := tables.Create(named(t, dst.Table), tu, st, dst.Database)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRefused, err)
	}
	return s.databases.Make(ctx, dst, ddl)
}
