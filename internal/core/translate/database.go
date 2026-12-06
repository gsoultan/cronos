// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Database names a SQL dialect a statement can be translated from or to.

package translate

import "fmt"

// Database names a SQL dialect a statement can be translated from or to.
type Database string

// The dialects a translation reads and writes.
const (
	Postgres   Database = "postgres"
	MySQL      Database = "mysql"
	SQLServer  Database = "sqlserver"
	ClickHouse Database = "clickhouse"
	SQLite     Database = "sqlite"
	DuckDB     Database = "duckdb"
)

// Title is how a person names the database.
func (d Database) Title() string {
	switch d {
	case Postgres:
		return "PostgreSQL"
	case MySQL:
		return "MySQL"
	case SQLServer:
		return "SQL Server"
	case ClickHouse:
		return "ClickHouse"
	case SQLite:
		return "SQLite"
	case DuckDB:
		return "DuckDB"
	}
	return string(d)
}

/*
ForDriver is the dialect a datasource's driver speaks.

Federated sources — object stores and spreadsheets — are queried through
DuckDB, so their SQL is DuckDB's whatever the data came from. `pgx` and
`mssql` are the older names registry.SQLDriver accepts for the same databases.
*/
func ForDriver(driver string) (Database, error) {
	switch driver {
	case "postgres", "pgx":
		return Postgres, nil
	case "mysql":
		return MySQL, nil
	case "sqlserver", "mssql":
		return SQLServer, nil
	case "clickhouse":
		return ClickHouse, nil
	case "sqlite":
		return SQLite, nil
	case "duckdb", "object-store", "google-sheets", "synology-office":
		return DuckDB, nil
	}
	return "", fmt.Errorf("%w: no SQL dialect for driver %q", ErrUnsupported, driver)
}

// postgresLike reports whether d reads Postgres's own syntax: `::` casts,
// ILIKE, date_trunc and quoted intervals.
func (d Database) postgresLike() bool { return d == Postgres || d == DuckDB }

// DefaultSchema is the schema a bare name means in d, which a translation
// drops from a qualified name because it names nothing in another vendor's
// database. Empty where a schema is a database of its own.
func (d Database) DefaultSchema() string {
	return map[Database]string{Postgres: "public", SQLServer: "dbo", SQLite: "main", DuckDB: "main"}[d]
}
