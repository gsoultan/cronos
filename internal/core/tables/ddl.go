// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Create writes a copied table, its key, partitions and indexes in the
// target's DDL.

package tables

import (
	"fmt"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/core/translate"
)

// Create writes the statements that make t in the target, kept as tu says.
// Run in order; the first creates the table, the rest its partitions and
// indexes.
func Create(t Table, tu Tuning, st Stats, to translate.Database) ([]string, error) {
	if _, err := targetOf(to); err != nil {
		return nil, err
	}
	w := writer{t: t, tu: tu, st: st, to: to}
	cols := make([]string, 0, len(t.Columns)+2)
	for _, c := range t.Columns {
		cols = append(cols, w.q(c.Name)+" "+w.columnType(c))
	}
	if key := w.primaryKey(); key != "" {
		cols = append(cols, key)
	}
	if to == translate.ClickHouse || to == translate.MySQL {
		cols = append(cols, w.inlineIndexes()...)
	}
	create := "CREATE TABLE " + w.table("") + " (\n  " + strings.Join(cols, ",\n  ") + "\n)" + w.tail()
	out := []string{create}
	if schema, _ := Split(t.Name); schema != "" {
		s, err := createSchema(to, schema)
		if err != nil {
			return nil, err
		}
		out = append([]string{s}, out...)
	}
	out = append(out, w.partitions()...)
	return append(out, w.indexes()...), nil
}

// targetOf refuses a target nothing is ever copied into: DuckDB here is the
// federation engine, not a database a datasource points at.
func targetOf(to translate.Database) (translate.Database, error) {
	switch to {
	case translate.Postgres, translate.MySQL, translate.SQLServer, translate.ClickHouse, translate.SQLite:
		return to, nil
	}
	return "", fmt.Errorf("%w: cannot copy a table into %s", ErrUnsupported, to.Title())
}

// writer carries one table's DDL.
type writer struct {
	t  Table
	tu Tuning
	st Stats
	to translate.Database
}

// q quotes a name the target's way.
func (w writer) q(name string) string { return Quote(w.to, name) }

// table is the table's name, schema and all, with suffix on its last part:
// a partition of sales.orders is sales.orders_2026_01.
func (w writer) table(suffix string) string {
	schema, bare := Split(w.t.Name)
	if schema == "" {
		return w.q(bare + suffix)
	}
	return w.q(schema) + "." + w.q(bare+suffix)
}

// bare is the table's name without its schema, which an index's name is
// built from: an index lives in its table's schema.
func (w writer) bare() string {
	_, b := Split(w.t.Name)
	return b
}

// Split cuts schema.name in two; a bare name has no schema.
func Split(name string) (schema, bare string) {
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		return name[:i], name[i+1:]
	}
	return "", name
}

// createSchema makes the schema a copied table goes into, where the target
// has them: a database in MySQL and ClickHouse, a schema elsewhere. SQLite's
// are attached files, which a copy does not make.
func createSchema(to translate.Database, schema string) (string, error) {
	q := Quote(to, schema)
	switch to {
	case translate.Postgres:
		return "CREATE SCHEMA IF NOT EXISTS " + q, nil
	case translate.MySQL, translate.ClickHouse:
		return "CREATE DATABASE IF NOT EXISTS " + q, nil
	case translate.SQLServer:
		return "IF SCHEMA_ID(N'" + strings.ReplaceAll(schema, "'", "''") + "') IS NULL EXEC(N'CREATE SCHEMA " +
			strings.ReplaceAll(q, "'", "''") + "')", nil
	}
	return "", fmt.Errorf("%w: SQLite has no schema %q to copy a table into", ErrUnsupported, schema)
}

// Quote writes a name the way to quotes one.
func Quote(to translate.Database, name string) string {
	switch to {
	case translate.MySQL:
		return "`" + strings.ReplaceAll(name, "`", "``") + "`"
	case translate.SQLServer:
		return "[" + strings.ReplaceAll(name, "]", "]]") + "]"
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func (w writer) list(cols []string) string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = w.q(c)
	}
	return strings.Join(out, ", ")
}

// primaryKey is the PRIMARY KEY clause. ClickHouse has none: its key is the
// ORDER BY. A Postgres partitioned table's key must hold the partition
// column, so it is added to the end.
func (w writer) primaryKey() string {
	key := w.tu.Key
	if len(key) == 0 || w.to == translate.ClickHouse {
		return ""
	}
	if w.tu.Partition != "" && w.to == translate.Postgres && !contains(key, w.tu.Partition) {
		key = append(append([]string{}, key...), w.tu.Partition)
	}
	if w.to == translate.SQLServer {
		return "CONSTRAINT " + w.q(name("pk", w.bare())) + " PRIMARY KEY CLUSTERED (" + w.list(key) + ")"
	}
	return "PRIMARY KEY (" + w.list(key) + ")"
}

// tail is what follows the column list: the engine, sort key and partition
// for ClickHouse, the partitioning for Postgres, the charset for MySQL.
func (w writer) tail() string {
	switch w.to {
	case translate.ClickHouse:
		engine := "MergeTree"
		order := w.tu.Sort
		if w.tu.Updates() {
			engine, order = "ReplacingMergeTree("+w.q(w.tu.Version)+")", w.tu.Key
		}
		s := "\nENGINE = " + engine
		if w.tu.Partition != "" {
			s += "\nPARTITION BY toYYYYMM(" + w.q(w.tu.Partition) + ")"
		}
		if len(order) == 0 {
			return s + "\nORDER BY tuple()"
		}
		return s + "\nORDER BY (" + w.list(order) + ")"
	case translate.Postgres:
		if w.tu.Partition != "" {
			return " PARTITION BY RANGE (" + w.q(w.tu.Partition) + ")"
		}
	case translate.MySQL:
		return " ENGINE=InnoDB DEFAULT CHARSET=utf8mb4"
	}
	return ""
}

// partitions are a Postgres partitioned table's monthly partitions, from the
// first month with data to two past the last, and a default for the rest.
func (w writer) partitions() []string {
	if w.tu.Partition == "" || w.to != translate.Postgres {
		return nil
	}
	var out []string
	m := time.Date(w.st.Earliest.Year(), w.st.Earliest.Month(), 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(w.st.Latest.Year(), w.st.Latest.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 2, 0)
	for ; !m.After(last) && len(out) < mostPartitions+3; m = m.AddDate(0, 1, 0) {
		out = append(out, fmt.Sprintf("CREATE TABLE %s PARTITION OF %s FOR VALUES FROM ('%s') TO ('%s')",
			w.table(m.Format("_2006_01")), w.table(""), m.Format("2006-01-02"), m.AddDate(0, 1, 0).Format("2006-01-02")))
	}
	return append(out, "CREATE TABLE "+w.table("_default")+" PARTITION OF "+w.table("")+" DEFAULT")
}

// inlineIndexes are the indexes written inside CREATE TABLE: ClickHouse's
// skipping indexes and MySQL's secondary ones.
func (w writer) inlineIndexes() []string {
	var out []string
	for _, ix := range w.tu.Indexes {
		n := w.q(name("ix", w.bare(), ix.Columns...))
		if w.to == translate.ClickHouse {
			out = append(out, "INDEX "+n+" "+w.list(ix.Columns)+" TYPE "+ix.Method+" GRANULARITY 4")
			continue
		}
		out = append(out, "INDEX "+n+" ("+w.mysqlParts(ix.Columns)+")")
	}
	return out
}

// mysqlParts lists index columns, with a prefix length on a text column too
// long to index whole.
func (w writer) mysqlParts(cols []string) string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = w.q(c)
		if col, ok := w.t.Column(c); ok && col.Kind == Text && w.textLength(col) == 0 {
			out[i] += "(191)"
		}
	}
	return strings.Join(out, ", ")
}

// indexes are the CREATE INDEX statements for the targets that write them
// apart from the table.
func (w writer) indexes() []string {
	if w.to == translate.ClickHouse || w.to == translate.MySQL {
		return nil
	}
	var out []string
	for _, ix := range w.tu.Indexes {
		if ix.Columns = w.indexable(ix); len(ix.Columns) == 0 {
			continue
		}
		n, on := w.q(name("ix", w.bare(), ix.Columns...)), w.table("")
		switch {
		case ix.Method == "brin":
			out = append(out, "CREATE INDEX "+n+" ON "+on+" USING brin ("+w.list(ix.Columns)+")")
		case ix.Method == "columnstore":
			out = append(out, "CREATE NONCLUSTERED COLUMNSTORE INDEX "+w.q(name("cs", w.bare()))+" ON "+on+" ("+w.list(ix.Columns)+")")
		case w.to == translate.SQLServer && len(ix.Include) > 0:
			out = append(out, "CREATE NONCLUSTERED INDEX "+n+" ON "+on+" ("+w.list(ix.Columns)+") INCLUDE ("+w.list(ix.Include)+")")
		default:
			out = append(out, "CREATE INDEX "+n+" ON "+on+" ("+w.list(ix.Columns)+")")
		}
	}
	return out
}

// name builds an object's name from its parts, short enough for every
// target: Postgres truncates at 63 bytes, and two truncated names collide.
func name(prefix, table string, cols ...string) string {
	n := prefix + "_" + table
	if len(cols) > 0 {
		n += "_" + strings.Join(cols, "_")
	}
	if len(n) > 60 {
		n = n[:51] + fmt.Sprintf("_%08x", fnv(n))
	}
	return n
}

func fnv(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint32(s[i])) * 16777619
	}
	return h
}

// indexable drops from a SQL Server index the text columns too long to be a
// key there; they stay readable through the table, only not through this
// index. A columnstore holds any column.
func (w writer) indexable(ix Index) []string {
	if w.to != translate.SQLServer || ix.Method == "columnstore" {
		return ix.Columns
	}
	var out []string
	for _, c := range ix.Columns {
		if col, ok := w.t.Column(c); ok && col.Kind == Text && w.textLength(col) == 0 {
			continue
		}
		out = append(out, c)
	}
	return out
}
