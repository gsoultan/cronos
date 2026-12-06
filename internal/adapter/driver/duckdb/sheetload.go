// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Loading a spreadsheet's tabs into tables and swapping them in.

//go:build duckdb

package duckdb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"

	goduckdb "github.com/marcboeker/go-duckdb/v2"
)

/*
replace makes the schema `name` hold exactly these tabs, all at once.

Built in a staging schema first and swapped in one transaction, so a report
running during a refresh reads the old copy or the new one and never half of
each — and a tab somebody deleted from the sheet is gone from the schema,
rather than lingering as yesterday's table.
*/
func replace(ctx context.Context, db *sql.DB, name string, tabs []sheet.Tab, maxRows int) error {
	tables, err := shaped(tabs, maxRows)
	if err != nil {
		return err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	staging := ident("_load_" + name)
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(
		"DROP SCHEMA IF EXISTS %s CASCADE; CREATE SCHEMA %s;", staging, staging)); err != nil {
		return err
	}
	defer conn.ExecContext(context.WithoutCancel(ctx), "DROP SCHEMA IF EXISTS "+staging+" CASCADE")
	for _, t := range tables {
		if err := stage(ctx, conn, "_load_"+name, t); err != nil {
			return fmt.Errorf("tab %q: %w", t.Name, err)
		}
	}
	return swap(ctx, conn, name, staging, tables)
}

// shaped is every tab that has columns, as a table, with names unique the way
// the engine compares them.
func shaped(tabs []sheet.Tab, maxRows int) ([]sheet.Table, error) {
	out := make([]sheet.Table, 0, len(tabs))
	seen := map[string]bool{}
	for _, tab := range tabs {
		t, err := sheet.Shape(tab, maxRows)
		if err != nil {
			return nil, err
		}
		if len(t.Columns) == 0 {
			// A blank tab is a table with no columns, which no engine can
			// create. Left out rather than failing the sheet it sits in.
			continue
		}
		base := t.Name
		for n := 2; seen[strings.ToLower(t.Name)]; n++ {
			t.Name = base + "_" + strconv.Itoa(n)
		}
		seen[strings.ToLower(t.Name)] = true
		out = append(out, t)
	}
	return out, nil
}

// stage creates one table in the staging schema and appends its rows.
func stage(ctx context.Context, conn *sql.Conn, schema string, t sheet.Table) error {
	cols := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		cols[i] = ident(c.Name) + " " + string(c.Type)
	}
	if _, err := conn.ExecContext(ctx, fmt.Sprintf("CREATE TABLE %s.%s (%s)",
		ident(schema), ident(t.Name), strings.Join(cols, ", "))); err != nil {
		return err
	}
	// The appender, not INSERTs: it writes columns straight into DuckDB's
	// vectors, where a statement per row would parse and bind a million
	// statements for a million rows.
	return conn.Raw(func(dc any) error {
		app, err := goduckdb.NewAppenderFromConn(dc.(driver.Conn), schema, t.Name)
		if err != nil {
			return err
		}
		row := make([]driver.Value, len(t.Columns))
		for _, r := range t.Rows {
			for i, v := range r {
				row[i] = v
			}
			if err := app.AppendRow(row...); err != nil {
				app.Close()
				return err
			}
		}
		return app.Close()
	})
}

// swap replaces the live schema with the staged tables in one transaction.
func swap(ctx context.Context, conn *sql.Conn, name, staging string, tables []sheet.Table) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	live := ident(name)
	stmts := []string{"DROP SCHEMA IF EXISTS " + live + " CASCADE", "CREATE SCHEMA " + live}
	for _, t := range tables {
		stmts = append(stmts, fmt.Sprintf("CREATE TABLE %s.%s AS SELECT * FROM %s.%s",
			live, ident(t.Name), staging, ident(t.Name)))
	}
	for _, s := range stmts {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ident quotes an identifier. Tab and column names are whatever somebody
// typed into a spreadsheet, and "Q1 Sales" or a header with a quote in it is
// a name, not SQL.
func ident(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
