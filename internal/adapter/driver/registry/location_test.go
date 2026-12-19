// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a source's location names its database and never its credentials.

package registry_test

import (
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
)

func TestLocateNamesTheDatabaseAndNotTheCredentials(t *testing.T) {
	cases := map[[2]string]string{
		{"postgres", "postgres://app:s3cret@DB.acme.internal:5432/warehouse?sslmode=require"}:     "postgres db.acme.internal:5432/warehouse",
		{"postgres", "host=db.acme.internal port=5432 dbname=warehouse user=app password=s3cret"}: "postgres db.acme.internal:5432/warehouse",
		{"mysql", "app:s3cret@tcp(my.acme:3306)/shop?parseTime=true"}:                             "mysql my.acme:3306/shop",
		{"mysql", "mysql://app:s3cret@my.acme:3306/shop"}:                                         "mysql my.acme:3306/shop",
		{"sqlserver", "sqlserver://sa:s3cret@ms.acme:1433?database=shop"}:                         "sqlserver ms.acme:1433/shop",
		{"clickhouse", "clickhouse://default:s3cret@ch.acme:9000/events"}:                         "clickhouse ch.acme:9000/events",
		{"bigquery", "bigquery://acme-prod/sales?credentials=czNjcmV0"}:                           "bigquery acme-prod/sales",
		{"snowflake", "app:s3cret@ACME-XY123/SALES/PUBLIC?warehouse=REPORTING"}:                   "snowflake acme-xy123/SALES",
		{"sqlite", "file:/data/app.db?mode=ro"}:                                                   "sqlite /data/app.db",
		{"postgres", "postgres://${secret:pg-host}/warehouse"}:                                    "",
	}
	for in, want := range cases {
		got := registry.Locate(in[0], in[1])
		if got != want {
			t.Errorf("Locate(%s, %s) = %q, want %q", in[0], in[1], got, want)
		}
		if strings.Contains(got, "s3cret") || strings.Contains(got, "app") && in[0] != "sqlite" {
			t.Errorf("credentials in %q", got)
		}
	}
}
