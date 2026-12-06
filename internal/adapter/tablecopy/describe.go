// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Describe reads a table's columns and key from the source's catalogue.

package tablecopy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// ErrNoTable is a table the source has no such name for.
var ErrNoTable = errors.New("tablecopy: no such table")

// columnsSQL lists a table's columns — name, declared type, precision, scale,
// nullable — in each catalogue's terms. The table and schema are bound, never
// written into the statement.
var columnsSQL = map[translate.Database]string{
	translate.Postgres: `SELECT column_name, data_type, COALESCE(numeric_precision, 0), COALESCE(numeric_scale, 0),
  is_nullable = 'YES' FROM information_schema.columns
  WHERE table_name = $1 AND table_schema = COALESCE(NULLIF($2, ''), current_schema()) ORDER BY ordinal_position`,
	translate.MySQL: `SELECT column_name, column_type, COALESCE(numeric_precision, 0), COALESCE(numeric_scale, 0),
  is_nullable = 'YES' FROM information_schema.columns
  WHERE table_name = ? AND table_schema = COALESCE(NULLIF(?, ''), DATABASE()) ORDER BY ordinal_position`,
	translate.SQLServer: `SELECT column_name, data_type, COALESCE(CAST(numeric_precision AS int), 0),
  COALESCE(numeric_scale, 0), CASE is_nullable WHEN 'YES' THEN 1 ELSE 0 END
  FROM information_schema.columns
  WHERE table_name = @p1 AND table_schema = COALESCE(NULLIF(@p2, ''), SCHEMA_NAME()) ORDER BY ordinal_position`,
	translate.ClickHouse: `SELECT name, type, toInt64(COALESCE(numeric_precision, 0)), toInt64(COALESCE(numeric_scale, 0)),
  startsWith(type, 'Nullable') FROM system.columns
  WHERE table = ? AND database = if(? = '', currentDatabase(), ?) ORDER BY position`,
}

// keySQL lists a table's primary key columns in order.
var keySQL = map[translate.Database]string{
	translate.Postgres: `SELECT a.attname FROM pg_index i
  JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
  WHERE i.indisprimary AND i.indrelid = to_regclass(quote_ident(COALESCE(NULLIF($2, ''), current_schema())) || '.' || quote_ident($1))
  ORDER BY array_position(i.indkey, a.attnum)`,
	translate.MySQL: `SELECT column_name FROM information_schema.key_column_usage
  WHERE table_name = ? AND table_schema = COALESCE(NULLIF(?, ''), DATABASE()) AND constraint_name = 'PRIMARY'
  ORDER BY ordinal_position`,
	translate.SQLServer: `SELECT k.column_name FROM information_schema.table_constraints c
  JOIN information_schema.key_column_usage k ON k.constraint_name = c.constraint_name AND k.table_schema = c.table_schema
  WHERE c.constraint_type = 'PRIMARY KEY' AND c.table_name = @p1
  AND c.table_schema = COALESCE(NULLIF(@p2, ''), SCHEMA_NAME()) ORDER BY k.ordinal_position`,
	translate.ClickHouse: `SELECT name FROM system.columns
  WHERE table = ? AND database = if(? = '', currentDatabase(), ?) AND is_in_primary_key ORDER BY position`,
}

// Describe reads table — schema.name or a bare name — from db's catalogue.
func Describe(ctx context.Context, db *sql.DB, from translate.Database, table string) (tables.Table, error) {
	schema, name := split(table)
	if from == translate.SQLite {
		return describeSQLite(ctx, db, name)
	}
	q, ok := columnsSQL[from]
	if !ok {
		return tables.Table{}, fmt.Errorf("%w: reading tables from %s", tables.ErrUnsupported, from.Title())
	}
	t := tables.Table{Name: name}
	var err error
	if t.Columns, err = columns(ctx, db, from, q, args(from, name, schema)); err != nil {
		return t, fmt.Errorf("tablecopy: describe %s: %w", table, err)
	}
	if len(t.Columns) == 0 {
		return t, fmt.Errorf("%w: %s", ErrNoTable, table)
	}
	t.Key, err = strings1(ctx, db, keySQL[from], args(from, name, schema)...)
	return t, err
}

// columns reads the catalogue's column list. Its rows are closed before it
// returns: SQL Server's driver keeps a finished result open while it might
// have another, which would hold the connection the key's query needs.
func columns(ctx context.Context, db *sql.DB, from translate.Database, q string, args []any) ([]tables.Column, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []tables.Column
	for rows.Next() {
		var c tables.Column
		var p, s int64
		if err := rows.Scan(&c.Name, &c.Source, &p, &s, &c.Nullable); err != nil {
			return nil, err
		}
		c.Kind, c.Precision, c.Scale = kindOf(from, c.Source, int(p), int(s))
		out = append(out, c)
	}
	return out, rows.Err()
}

// args binds a table and schema. ClickHouse's statement names the schema
// twice, and ? is positional there.
func args(from translate.Database, name, schema string) []any {
	if from == translate.ClickHouse {
		return []any{name, schema, schema}
	}
	return []any{name, schema}
}

func split(table string) (schema, name string) {
	if i := strings.LastIndexByte(table, '.'); i >= 0 {
		return table[:i], table[i+1:]
	}
	return "", table
}

// strings1 reads one column of strings.
func strings1(ctx context.Context, db *sql.DB, q string, args ...any) ([]string, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// describeSQLite reads PRAGMA table_info, whose pk column numbers the key's
// columns from 1.
func describeSQLite(ctx context.Context, db *sql.DB, name string) (tables.Table, error) {
	t := tables.Table{Name: name}
	rows, err := db.QueryContext(ctx, "SELECT name, type, \"notnull\", pk FROM pragma_table_info(?)", name)
	if err != nil {
		return t, fmt.Errorf("tablecopy: describe %s: %w", name, err)
	}
	defer rows.Close()
	keys := map[int64]string{}
	for rows.Next() {
		var c tables.Column
		var notNull, pk int64
		if err := rows.Scan(&c.Name, &c.Source, &notNull, &pk); err != nil {
			return t, err
		}
		c.Nullable = notNull == 0 && pk == 0
		c.Kind, c.Precision, c.Scale = kindOf(translate.SQLite, c.Source, 0, 0)
		t.Columns = append(t.Columns, c)
		if pk > 0 {
			keys[pk] = c.Name
		}
	}
	for i := int64(1); keys[i] != ""; i++ {
		t.Key = append(t.Key, keys[i])
	}
	if len(t.Columns) == 0 {
		return t, fmt.Errorf("%w: %s", ErrNoTable, name)
	}
	return t, rows.Err()
}
