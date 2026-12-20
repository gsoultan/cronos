// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that the default build registers the warehouse drivers.

//go:build !nowarehouse

package boot

import (
	"database/sql"
	"slices"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
)

// A bigquery or snowflake datasource opens through a driver this binary
// registered, unless it was built with nowarehouse.
func TestWarehouseDriversAreRegistered(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]string{
		"bigquery":  "cronos-bigquery",
		"snowflake": "cronos-snowflake",
	} {
		got := registry.SQLDriver(name)
		if got != want {
			t.Errorf("driver %q opens as %q, want %q", name, got, want)
		}
		if !slices.Contains(sql.Drivers(), got) {
			t.Errorf("driver %q opens as %q, which this binary never registered", name, got)
		}
	}
}
