// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// What each database calls a column type, and how it declares a table.

package main

// kind is a column's type as the sample means it, before a database names it.
type kind int

const (
	text kind = iota
	integer
	money
	date
)

// dialect is one database's spelling of the same four types.
type dialect struct {
	name string
	// load is the comment at the top of the file: how to apply it with that
	// database's own client, which is how somebody installing the sample into
	// their own database will do it.
	load  string
	types map[kind]string
	// keyed declares the primary key in the column list; ClickHouse has no
	// such constraint and orders the table by it instead.
	keyed bool
	// engine follows the closing parenthesis, for the database that needs one.
	engine string
}

var dialects = []dialect{
	{
		name:  "sqlite",
		load:  "sqlite3 rls.db < sqlite.sql   — or CRONOS_SEED, which is what scripts/rls-sample.sh does",
		types: map[kind]string{text: "TEXT", integer: "INTEGER", money: "REAL", date: "TEXT"},
		keyed: true,
	},
	{
		name:  "postgres",
		load:  "psql \"$DSN\" -v ON_ERROR_STOP=1 -f postgres.sql",
		types: map[kind]string{text: "VARCHAR(200)", integer: "INTEGER", money: "NUMERIC(12,2)", date: "DATE"},
		keyed: true,
	},
	{
		name:  "mysql",
		load:  "mysql -h HOST -u USER -p DATABASE < mysql.sql   (MySQL 8 and MariaDB)",
		types: map[kind]string{text: "VARCHAR(200)", integer: "INT", money: "DECIMAL(12,2)", date: "DATE"},
		keyed: true,
	},
	{
		name:  "sqlserver",
		load:  "sqlcmd -S HOST -U USER -d DATABASE -b -i sqlserver.sql   (SQL Server 2016 and later)",
		types: map[kind]string{text: "VARCHAR(200)", integer: "INT", money: "DECIMAL(12,2)", date: "DATE"},
		keyed: true,
	},
	{
		name:   "clickhouse",
		load:   "clickhouse-client --database DATABASE --multiquery < clickhouse.sql",
		types:  map[kind]string{text: "String", integer: "Int32", money: "Decimal(12,2)", date: "Date"},
		engine: "ENGINE = MergeTree ORDER BY ",
	},
	{
		name:  "duckdb",
		load:  "duckdb rls.duckdb < duckdb.sql",
		types: map[kind]string{text: "VARCHAR", integer: "INTEGER", money: "DECIMAL(12,2)", date: "DATE"},
		keyed: true,
	},
}
