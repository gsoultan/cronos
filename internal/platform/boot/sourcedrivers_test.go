// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package boot covering sourcedrivers.

package boot

import (
	"database/sql"
	"slices"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
)

/*
Every driver name a datasource may carry opens through a driver this binary
registered, and the ones caduceus speaks open through caduceus.

The configured CRONOS_DSN database was opened with cfg.Driver as written, so
CRONOS_DRIVER=postgres failed with "unknown driver" — pgx registered itself as
`pgx`, and only the registry mapped one name to the other. Both paths now go
through registry.SQLDriver, and this pins what it answers to what boot imports.
*/
func TestEverySourceDriverIsRegistered(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]string{
		"postgres":   "caduceus",
		"pgx":        "caduceus",
		"mysql":      "caduceus-mysql",
		"sqlserver":  "caduceus-sqlserver",
		"mssql":      "caduceus-sqlserver",
		"clickhouse": "caduceus-clickhouse",
		// caduceus has no SQLite driver, so this one is not caduceus.
		"sqlite": "sqlite",
	} {
		got := registry.SQLDriver(name)
		if got != want {
			t.Errorf("driver %q opens as %q, want %q", name, got, want)
		}
		if !slices.Contains(sql.Drivers(), got) {
			t.Errorf("driver %q opens as %q, which this binary never registered", name, got)
		}
		if _, err := dialectFor(name); err != nil {
			t.Errorf("driver %q: %v", name, err)
		}
	}
}
