// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Make creates a table in the target; Copy streams the rows into it.

package tablecopy

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// blockRows is how many rows go to ClickHouse at once: it stores each insert
// as a part and merges parts later, so fewer, larger inserts are cheaper.
const blockRows = 20_000

// Make runs the statements tables.Create wrote, in order.
func Make(ctx context.Context, to Side, ddl []string) error {
	for _, stmt := range ddl {
		if _, err := to.DB.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("tablecopy: create %s: %w\n%s", to.Table, err, stmt)
		}
	}
	return nil
}

// Copy streams every row of from's table into to's, a batch at a time, and
// returns how many it wrote. done, if set, hears the running count after
// each batch.
//
// Only one batch is ever held: the source is read as a cursor and each batch
// is written before the next is read. A table with a key is upserted, so a
// copy cut short can simply be run again.
func Copy(ctx context.Context, from, to Side, t tables.Table, tu tables.Tuning, done func(int64)) (int64, error) {
	names := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		names[i] = c.Name
	}
	names = quoted(from.Database, names)
	fin, err := final(ctx, from)
	if err != nil {
		return 0, fmt.Errorf("tablecopy: read %s: %w", from.Table, err)
	}
	q := "SELECT " + strings.Join(names, ", ") + " FROM " + source(from.Database, from.Table) + fin
	if len(tu.Order) > 0 { // lay the copy out in the order its block-range index reads
		q += " ORDER BY " + strings.Join(quoted(from.Database, tu.Order), ", ")
	}
	rows, err := from.DB.QueryContext(ctx, q)
	if err != nil {
		return 0, fmt.Errorf("tablecopy: read %s: %w", from.Table, err)
	}
	defer rows.Close()
	b := batch{to: to, t: t, tu: tu, size: tables.Placeholders(to.Database, len(t.Columns))}
	if to.Database == translate.ClickHouse {
		b.size = blockRows
	}
	return b.stream(ctx, rows, done)
}

// stream writes each row the cursor yields, a batch at a time.
func (b *batch) stream(ctx context.Context, rows *sql.Rows, done func(int64)) (int64, error) {
	cells := make([]any, len(b.t.Columns))
	ptrs := make([]any, len(cells))
	for i := range cells {
		ptrs[i] = &cells[i]
	}
	var n int64
	var err error
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return n, err
		}
		if err := b.add(cells); err != nil {
			return n, err
		}
		if b.rows == b.size {
			if n, err = b.flush(ctx, n, done); err != nil {
				return n, err
			}
		}
	}
	if err := rows.Err(); err != nil {
		return n, err
	}
	return b.flush(ctx, n, done)
}

// batch is the rows read and not yet written.
type batch struct {
	to   Side
	t    tables.Table
	tu   tables.Tuning
	size int
	rows int
	args []any
}

func (b *batch) add(cells []any) error {
	for i, v := range cells {
		x, err := convert(v, b.t.Columns[i], b.to.Database)
		if err != nil {
			return err
		}
		b.args = append(b.args, x)
	}
	b.rows++
	return nil
}

func (b *batch) flush(ctx context.Context, n int64, done func(int64)) (int64, error) {
	if b.rows == 0 {
		return n, nil
	}
	if err := b.write(ctx); err != nil {
		return n, fmt.Errorf("tablecopy: write %s: %w", b.to.Table, err)
	}
	n += int64(b.rows)
	b.rows, b.args = 0, b.args[:0]
	if done != nil {
		done(n)
	}
	return n, nil
}

// write sends the batch: as one multi-row upsert, or to ClickHouse as a
// columnar block — an INSERT prepared in a transaction takes a row per Exec
// and Commit sends them together, which ClickHouse reads far faster than
// a VALUES list it must parse.
func (b *batch) write(ctx context.Context) error {
	t := b.t
	t.Name = b.to.Table
	stmt, err := tables.Insert(t, b.tu, b.to.Database, b.rows)
	if err != nil {
		return err
	}
	if b.to.Database != translate.ClickHouse {
		_, err = b.to.DB.ExecContext(ctx, stmt, b.args...)
		return err
	}
	tx, err := b.to.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	prep, err := tx.PrepareContext(ctx, stmt[:strings.Index(stmt, " VALUES ")])
	if err != nil {
		return err
	}
	width := len(b.t.Columns)
	for r := range b.rows {
		if _, err := prep.ExecContext(ctx, b.args[r*width:(r+1)*width]...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func quoted(d translate.Database, names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = tables.Quote(d, n)
	}
	return out
}
