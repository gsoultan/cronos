// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests the DDL and upserts each target is given.

package tables_test

import (
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

func TestCreateWritesEachTargetsDDL(t *testing.T) {
	cases := []struct {
		to   translate.Database
		rows int64
		want []string
	}{
		{translate.ClickHouse, tables.Large, []string{`"region" LowCardinality(String)`, `"note" Nullable(String)`,
			`ENGINE = ReplacingMergeTree("updated_at")`, `PARTITION BY toYYYYMM("placed")`, `ORDER BY ("id")`,
			`INDEX "ix_orders_region" "region" TYPE bloom_filter GRANULARITY 4`, `"amount" Decimal(12, 2)`}},
		{translate.Postgres, tables.Huge, []string{`PRIMARY KEY ("id", "placed")`, `PARTITION BY RANGE ("placed")`,
			`CREATE TABLE "orders_2024_01" PARTITION OF "orders" FOR VALUES FROM ('2024-01-01') TO ('2024-02-01')`,
			`CREATE TABLE "orders_default" PARTITION OF "orders" DEFAULT`,
			`CREATE INDEX "ix_orders_region_status_placed" ON "orders" ("region", "status", "placed")`}},
		{translate.SQLServer, tables.Large, []string{`CONSTRAINT [pk_orders] PRIMARY KEY CLUSTERED ([id])`,
			`[region] nvarchar(64)`, `[note] nvarchar(max),`,
			`CREATE NONCLUSTERED INDEX [ix_orders_region_status_placed] ON [orders] ([region], [status], [placed]) INCLUDE ([amount])`,
			`CREATE NONCLUSTERED COLUMNSTORE INDEX [cs_orders] ON [orders]`}},
		{translate.MySQL, 5000, []string{"`region` VARCHAR(64)", "INDEX `ix_orders_region_status_placed` (`region`, `status`, `placed`)",
			"ENGINE=InnoDB DEFAULT CHARSET=utf8mb4"}},
		{translate.SQLite, 5000, []string{`PRIMARY KEY ("id")`, `CREATE INDEX "ix_orders_customer_id" ON "orders" ("customer_id")`}},
	}
	for _, c := range cases {
		st := stats(c.rows)
		ddl, err := tables.Create(orders, tables.Tune(orders, reads, st, c.to), st, c.to)
		if err != nil {
			t.Fatal(err)
		}
		all := strings.Join(ddl, ";\n")
		for _, w := range c.want {
			if !strings.Contains(all, w) {
				t.Errorf("%s: missing %s in\n%s", c.to, w, all)
			}
		}
	}
	if _, err := tables.Create(orders, tables.Tuning{}, tables.Stats{}, translate.DuckDB); err == nil {
		t.Error("DuckDB is not a copy target")
	}
}

func TestInsertUpsertsWhereThereIsAKey(t *testing.T) {
	tu := tables.Tuning{Key: []string{"id"}}
	small := tables.Table{Name: "t", Columns: []tables.Column{{Name: "id"}, {Name: "v"}}}
	want := map[translate.Database]string{
		translate.Postgres:   `INSERT INTO "t" ("id", "v") VALUES ($1, $2), ($3, $4) ON CONFLICT ("id") DO UPDATE SET "v" = excluded."v"`,
		translate.SQLite:     `INSERT INTO "t" ("id", "v") VALUES (?, ?), (?, ?) ON CONFLICT ("id") DO UPDATE SET "v" = excluded."v"`,
		translate.MySQL:      "INSERT INTO `t` (`id`, `v`) VALUES (?, ?), (?, ?) ON DUPLICATE KEY UPDATE `v` = VALUES(`v`)",
		translate.ClickHouse: `INSERT INTO "t" ("id", "v") VALUES (?, ?), (?, ?)`,
		translate.SQLServer: `MERGE INTO [t] AS d USING (VALUES (@p1, @p2), (@p3, @p4)) AS s ([id], [v]) ON d.[id] = s.[id]` +
			` WHEN MATCHED THEN UPDATE SET d.[v] = s.[v] WHEN NOT MATCHED THEN INSERT ([id], [v]) VALUES (s.[id], s.[v]);`,
	}
	for to, w := range want {
		got, err := tables.Insert(small, tu, to, 2)
		if err != nil || got != w {
			t.Errorf("%s:\n got %s\nwant %s (%v)", to, got, w, err)
		}
	}
	if n := tables.Placeholders(translate.SQLServer, 9); n != 222 {
		t.Errorf("SQL Server batch of 9 columns: %d rows", n)
	}
}

func TestASchemaIsMadeAndNamedEverywhere(t *testing.T) {
	sales := orders
	sales.Name = "sales.orders"
	st := stats(tables.Huge)
	for to, want := range map[translate.Database][]string{
		translate.Postgres: {`CREATE SCHEMA IF NOT EXISTS "sales"`, `CREATE TABLE "sales"."orders" (`,
			`CREATE TABLE "sales"."orders_2024_01" PARTITION OF "sales"."orders"`, `ON "sales"."orders" ("region"`},
		translate.SQLServer:  {`IF SCHEMA_ID(N'sales') IS NULL EXEC(N'CREATE SCHEMA [sales]')`, `CONSTRAINT [pk_orders]`},
		translate.ClickHouse: {`CREATE DATABASE IF NOT EXISTS "sales"`, `CREATE TABLE "sales"."orders"`},
	} {
		ddl, err := tables.Create(sales, tables.Tune(sales, reads, st, to), st, to)
		if err != nil {
			t.Fatal(err)
		}
		all := strings.Join(ddl, ";\n")
		for _, w := range want {
			if !strings.Contains(all, w) {
				t.Errorf("%s: missing %s in\n%s", to, w, all)
			}
		}
	}
	if _, err := tables.Create(sales, tables.Tuning{}, st, translate.SQLite); err == nil {
		t.Error("SQLite was given a schema")
	}
}
