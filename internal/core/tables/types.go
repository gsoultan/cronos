// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A column's type in the target's DDL.

package tables

import (
	"fmt"

	"github.com/gsoultan/cronos/internal/core/translate"
)

// storage is each kind's type per target, in the order postgres, mysql,
// sqlserver, clickhouse, sqlite. Text and decimal are written by their own
// functions, because their length and precision decide them.
var storage = map[Kind][5]string{
	Int:       {"integer", "INT", "int", "Int32", "INTEGER"},
	BigInt:    {"bigint", "BIGINT", "bigint", "Int64", "INTEGER"},
	Float:     {"double precision", "DOUBLE", "float", "Float64", "REAL"},
	Date:      {"date", "DATE", "date", "Date32", "TEXT"},
	Timestamp: {"timestamp", "DATETIME(6)", "datetime2", "DateTime64(6)", "TEXT"},
	Bool:      {"boolean", "TINYINT(1)", "bit", "Bool", "INTEGER"},
	Bytes:     {"bytea", "LONGBLOB", "varbinary(max)", "String", "BLOB"},
}

func slot(to translate.Database) int {
	return map[translate.Database]int{translate.Postgres: 0, translate.MySQL: 1, translate.SQLServer: 2,
		translate.ClickHouse: 3, translate.SQLite: 4}[to]
}

// columnType is c's type in the target, nullability included.
func (w writer) columnType(c Column) string {
	var t string
	switch c.Kind {
	case Text:
		t = w.textType(c)
	case Decimal:
		t = w.decimalType(c)
	default:
		t = storage[c.Kind][slot(w.to)]
	}
	if w.to == translate.ClickHouse {
		return w.clickHouseType(c, t)
	}
	if !c.Nullable {
		return t + " NOT NULL"
	}
	return t
}

// clickHouseType wraps a nullable column in Nullable and a dictionary column
// in LowCardinality — in that order, which is the only one ClickHouse takes.
func (w writer) clickHouseType(c Column, t string) string {
	if c.Nullable && !contains(w.tu.Key, c.Name) && !contains(w.tu.Sort, c.Name) && c.Name != w.tu.Version {
		t = "Nullable(" + t + ")"
	}
	if contains(w.tu.Compact, c.Name) {
		t = "LowCardinality(" + t + ")"
	}
	return t
}

// textType is a text column's type. MySQL and SQL Server cannot index a
// TEXT or nvarchar(max), so a text column a key or an index holds gets a
// bounded type, sized from its longest value with room to grow.
func (w writer) textType(c Column) string {
	n := w.textLength(c)
	switch w.to {
	case translate.Postgres:
		return "text"
	case translate.MySQL:
		if n > 0 {
			return fmt.Sprintf("VARCHAR(%d)", n)
		}
		return "TEXT"
	case translate.SQLServer:
		if n > 0 {
			return fmt.Sprintf("nvarchar(%d)", n)
		}
		return "nvarchar(max)"
	case translate.ClickHouse:
		return "String"
	}
	return "TEXT"
}

// textLength is the bounded length for an indexed text column in MySQL or
// SQL Server, or 0 for an unbounded type: not indexed, or longer than the
// target can index.
func (w writer) textLength(c Column) int {
	if !w.indexed(c.Name) {
		return 0
	}
	// MySQL's composite keys share 3,072 bytes and SQL Server's 1,700: a cap
	// per column that leaves room for a second and a third.
	most := map[translate.Database]int{translate.MySQL: 255, translate.SQLServer: 400}[w.to]
	longest := w.st.Longest[c.Name]
	n := max(64, longest+longest/4)
	if longest == 0 && w.st.Rows > 0 {
		n = 255
	}
	if n > most {
		return 0
	}
	return n
}

// indexed reports whether a key or an index holds the column.
func (w writer) indexed(col string) bool {
	if contains(w.tu.Key, col) {
		return true
	}
	for _, ix := range w.tu.Indexes {
		if ix.Method != "columnstore" && contains(ix.Columns, col) {
			return true
		}
	}
	return false
}

// decimalType keeps the source's precision and scale, within what the target
// allows; an open decimal becomes (38, 10), because MySQL reads a bare
// DECIMAL as (10, 0) and would drop every decimal place.
func (w writer) decimalType(c Column) string {
	p, s := c.Precision, c.Scale
	if p == 0 {
		if w.to == translate.Postgres {
			return "numeric"
		}
		p, s = 38, 10
	}
	limit := map[translate.Database]int{translate.MySQL: 65, translate.SQLServer: 38, translate.ClickHouse: 76}[w.to]
	if limit > 0 && p > limit {
		p = limit
	}
	s = min(s, p)
	name := map[translate.Database]string{translate.Postgres: "numeric", translate.MySQL: "DECIMAL",
		translate.SQLServer: "decimal", translate.ClickHouse: "Decimal", translate.SQLite: "NUMERIC"}[w.to]
	if w.to == translate.SQLite {
		return name
	}
	return fmt.Sprintf("%s(%d, %d)", name, p, s)
}

// Placeholders are how many rows one INSERT carries into the target: as many
// as fit under its limit on bound arguments, and never more than a thousand,
// which is SQL Server's limit on a VALUES list and a batch small enough to
// hold in memory whatever the row.
func Placeholders(to translate.Database, columns int) int {
	limit := map[translate.Database]int{translate.Postgres: 60000, translate.MySQL: 60000,
		translate.SQLServer: 2000, translate.SQLite: 30000, translate.ClickHouse: 100000}[to]
	return max(1, min(1000, limit/max(1, columns)))
}
