// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Maps a datasource's driver to its SQL dialect and its database/sql driver
// name.

package registry

import (
	"fmt"

	"github.com/gsoultan/cronos/internal/core/query"
)

// dialectFor maps a driver to the SQL it speaks.
//
// A closed table, because guessing produces statements that are subtly wrong
// rather than statements that fail: a placeholder style that happens to parse
// binds the wrong values to the right-looking query.
func dialectFor(driver string) (query.Dialect, error) {
	switch driver {
	case "postgres", "pgx", "duckdb":
		return query.Postgres{}, nil
	case "sqlite":
		return query.SQLite{}, nil
	case "mysql":
		return query.MySQL{}, nil
	case "sqlserver", "mssql":
		return query.SQLServer{}, nil
	case "clickhouse":
		return query.ClickHouse{}, nil
	case "bigquery":
		return query.BigQuery{}, nil
	case "snowflake":
		return query.Snowflake{}, nil
	}
	return nil, fmt.Errorf("registry: no dialect for driver %q", driver)
}

/*
SQLDriver maps a datasource's driver to the database/sql name it is opened
with.

Every source database cronos reads goes through caduceus
(github.com/gsoultan/caduceus) where caduceus speaks it: Postgres, MySQL and
MariaDB, SQL Server, and ClickHouse. Another driver is registered only for what caduceus
does not cover — SQLite (modernc.org/sqlite), DuckDB for federation, and the
BigQuery and Snowflake warehouses. So the
name in a definition says which database, and this says which driver: the two
are not the same word, and a definition never has to know which package the
binary imported.

`pgx` and `mssql` are accepted as the names older definitions used. `pgx` was
the Postgres driver's own registration before caduceus; `mssql` is what most
people type for SQL Server. Both mean the same database as the canonical name,
so both open through the same driver rather than failing with "unknown driver
(forgotten import?)", which reads like a build problem and is a naming one.

Exported because boot opens the configured CRONOS_DSN database with it too:
that is a source database as much as a defined one, and a second mapping is
how the two would drift onto different drivers.
*/
func SQLDriver(driver string) string {
	switch driver {
	case "postgres", "pgx":
		return "caduceus"
	case "mysql":
		return "caduceus-mysql"
	case "sqlserver", "mssql":
		return "caduceus-sqlserver"
	case "clickhouse":
		return "caduceus-clickhouse"
	// The two warehouses caduceus does not speak: BigQuery through Google's
	// own client, Snowflake through Snowflake's own driver. Both registered
	// by cronos under its own names; see their packages.
	case "bigquery":
		return "cronos-bigquery"
	case "snowflake":
		return "cronos-snowflake"
	}
	return driver
}
