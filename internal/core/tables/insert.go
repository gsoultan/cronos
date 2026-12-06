// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Insert writes the statement that puts a batch of copied rows into the
// target, replacing rows already there.

package tables

import (
	"strings"

	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/translate"
)

/*
Insert writes the statement that puts rows rows of t into the target, with
every value a bound argument.

A table with a key is written by upsert, so copying it again refreshes it
rather than failing on the first row already there: ON CONFLICT in Postgres
and SQLite, ON DUPLICATE KEY in MySQL, MERGE in SQL Server. ClickHouse is
always a plain INSERT; a table whose rows change is a ReplacingMergeTree
there, which keeps the latest version of a key itself.
*/
func Insert(t Table, tu Tuning, to translate.Database, rows int) (string, error) {
	if _, err := targetOf(to); err != nil {
		return "", err
	}
	w := writer{t: t, tu: tu, to: to}
	names := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		names[i] = c.Name
	}
	values := w.values(rows)
	if len(tu.Key) == 0 || to == translate.ClickHouse {
		return "INSERT INTO " + w.q(t.Name) + " (" + w.list(names) + ") VALUES " + values, nil
	}
	if to == translate.SQLServer {
		return w.merge(names, values), nil
	}
	return "INSERT INTO " + w.q(t.Name) + " (" + w.list(names) + ") VALUES " + values + w.onConflict(names), nil
}

// values is rows parenthesised lists of placeholders.
func (w writer) values(rows int) string {
	d := dialect(w.to)
	var b strings.Builder
	n := 0
	for r := 0; r < rows; r++ {
		if r > 0 {
			b.WriteString(", ")
		}
		b.WriteByte('(')
		for c := range w.t.Columns {
			if c > 0 {
				b.WriteString(", ")
			}
			n++
			b.WriteString(d.At(n))
		}
		b.WriteByte(')')
	}
	return b.String()
}

// onConflict is the upsert clause for Postgres, SQLite and MySQL.
func (w writer) onConflict(names []string) string {
	rest := without(names, w.tu.Key...)
	set := make([]string, len(rest))
	for i, c := range rest {
		switch w.to {
		case translate.MySQL:
			set[i] = w.q(c) + " = VALUES(" + w.q(c) + ")"
		default:
			set[i] = w.q(c) + " = excluded." + w.q(c)
		}
	}
	if w.to == translate.MySQL {
		if len(set) == 0 { // every column is the key: nothing to update
			set = []string{w.q(w.tu.Key[0]) + " = " + w.q(w.tu.Key[0])}
		}
		return " ON DUPLICATE KEY UPDATE " + strings.Join(set, ", ")
	}
	if len(set) == 0 {
		return " ON CONFLICT (" + w.list(w.tu.Key) + ") DO NOTHING"
	}
	return " ON CONFLICT (" + w.list(w.tu.Key) + ") DO UPDATE SET " + strings.Join(set, ", ")
}

// merge is SQL Server's upsert: the batch as a table of values, matched on
// the key.
func (w writer) merge(names []string, values string) string {
	on := make([]string, len(w.tu.Key))
	for i, k := range w.tu.Key {
		on[i] = "d." + w.q(k) + " = s." + w.q(k)
	}
	rest := without(names, w.tu.Key...)
	set := make([]string, len(rest))
	for i, c := range rest {
		set[i] = "d." + w.q(c) + " = s." + w.q(c)
	}
	src := make([]string, len(names))
	for i, c := range names {
		src[i] = "s." + w.q(c)
	}
	stmt := "MERGE INTO " + w.q(w.t.Name) + " AS d USING (VALUES " + values + ") AS s (" + w.list(names) + ")" +
		" ON " + strings.Join(on, " AND ")
	if len(set) > 0 {
		stmt += " WHEN MATCHED THEN UPDATE SET " + strings.Join(set, ", ")
	}
	return stmt + " WHEN NOT MATCHED THEN INSERT (" + w.list(names) + ") VALUES (" + strings.Join(src, ", ") + ");"
}

// dialect is the placeholder style each target binds arguments with.
func dialect(to translate.Database) query.Dialect {
	switch to {
	case translate.Postgres:
		return query.Postgres{}
	case translate.MySQL:
		return query.MySQL{}
	case translate.SQLServer:
		return query.SQLServer{}
	case translate.ClickHouse:
		return query.ClickHouse{}
	}
	return query.SQLite{}
}
