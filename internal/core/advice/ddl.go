// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The statements a fix proposes, in each database's own dialect.

package advice

import (
	"fmt"
	"strings"
)

// quote quotes an identifier for driver, doubling the quote character inside
// it. Names come from the database's own catalogue, and are quoted anyway.
func quote(driver, name string) string {
	switch driver {
	case "mysql", "clickhouse":
		return "\x60" + strings.ReplaceAll(name, "\x60", "\x60\x60") + "\x60"
	case "sqlserver", "mssql":
		return "[" + strings.ReplaceAll(name, "]", "]]") + "]"
	}
	return "\"" + strings.ReplaceAll(name, "\"", "\"\"") + "\""
}

// qualified is schema.table, or table where the schema is the default.
func qualified(driver, schema, table string) string {
	if schema == "" || schema == "public" || schema == "dbo" {
		return quote(driver, table)
	}
	return quote(driver, schema) + "." + quote(driver, table)
}

func quoteAll(driver string, cols []string) string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = quote(driver, c)
	}
	return strings.Join(out, ", ")
}

/*
indexName is ix_<table>_<columns>, the name the table-copy work gives the same
index, so both arrive at one name for one index. Past 60 bytes it is cut and
a hash added: Postgres truncates at 63, and two truncated names collide.
*/
func indexName(table string, cols ...string) string {
	n := "ix_" + table + "_" + strings.Join(cols, "_")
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

// createIndex is the online way to add an index on driver, and what to know.
func createIndex(driver, schema, table string, cols, include []string) Fix {
	name, on := quote(driver, indexName(table, cols...)), qualified(driver, schema, table)
	list := quoteAll(driver, cols)
	switch driver {
	case "postgres", "pgx":
		return Fix{SQL: "CREATE INDEX CONCURRENTLY " + name + " ON " + on + " (" + list + ");", Online: true,
			Notes: []string{"CONCURRENTLY does not block writes, takes longer, and cannot run inside a transaction."}}
	case "mysql":
		return Fix{SQL: "ALTER TABLE " + on + " ADD INDEX " + name + " (" + list + "), ALGORITHM=INPLACE, LOCK=NONE;", Online: true,
			Notes: []string{"InnoDB builds it in place; writes continue while it does."}}
	case "sqlserver", "mssql":
		sql := "CREATE NONCLUSTERED INDEX " + name + " ON " + on + " (" + list + ")"
		if len(include) > 0 {
			sql += " INCLUDE (" + quoteAll(driver, include) + ")"
		}
		return Fix{SQL: sql + " WITH (ONLINE = ON);", Online: true,
			Notes: []string{"ONLINE = ON needs Enterprise, Developer or Azure SQL; on Standard, remove it and run it in a quiet hour."}}
	}
	return Fix{SQL: "CREATE INDEX " + name + " ON " + on + " (" + list + ");",
		Notes: []string{"SQLite locks the database while it builds the index."}}
}

// analyze gathers a table's statistics again on driver.
func analyze(driver, schema, table string) string {
	on := qualified(driver, schema, table)
	switch driver {
	case "mysql":
		return "ANALYZE TABLE " + on + ";"
	case "sqlserver", "mssql":
		return "UPDATE STATISTICS " + on + " WITH FULLSCAN;"
	}
	return "ANALYZE " + on + ";"
}
