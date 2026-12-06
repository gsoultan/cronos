// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests the keys, indexes and partitions Tune proposes for each target.

package tables_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// orders is a table whose rows change: it has a key and an updated_at.
var orders = tables.Table{Name: "orders", Key: []string{"id"}, Columns: []tables.Column{
	{Name: "id", Kind: tables.BigInt},
	{Name: "region", Kind: tables.Text},
	{Name: "status", Kind: tables.Text},
	{Name: "customer_id", Kind: tables.Int},
	{Name: "amount", Kind: tables.Decimal, Precision: 12, Scale: 2},
	{Name: "placed", Kind: tables.Timestamp},
	{Name: "updated_at", Kind: tables.Timestamp},
	{Name: "note", Kind: tables.Text, Nullable: true},
}}

// reads is what a dashboard does with it: filter by region and status, read
// a range of dates, join customers, sum amounts.
var reads = []tables.Use{
	{Column: "region", Role: translate.Filtered}, {Column: "region", Role: translate.Filtered},
	{Column: "status", Role: translate.Filtered}, {Column: "placed", Role: translate.Ranged},
	{Column: "placed", Role: translate.Bucketed}, {Column: "customer_id", Role: translate.Joined},
	{Column: "amount", Role: translate.Measured},
}

func stats(rows int64) tables.Stats {
	return tables.Stats{Rows: rows, Distinct: map[string]int64{"region": 5, "status": 3, "customer_id": 9000},
		Longest:  map[string]int{"region": 8, "status": 9, "note": 3000},
		Earliest: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), Latest: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)}
}

func TestARowStoreIsIndexedForWhatReportsFilter(t *testing.T) {
	for _, to := range []translate.Database{translate.Postgres, translate.MySQL, translate.SQLServer, translate.SQLite} {
		tu := tables.Tune(orders, reads, stats(5000), to)
		if tu.Version != "updated_at" || !slices.Equal(tu.Key, []string{"id"}) {
			t.Errorf("%s: key %v version %q", to, tu.Key, tu.Version)
		}
		if len(tu.Indexes) != 2 || !slices.Equal(tu.Indexes[0].Columns, []string{"region", "status", "placed"}) ||
			!slices.Equal(tu.Indexes[1].Columns, []string{"customer_id"}) {
			t.Errorf("%s: indexes %+v", to, tu.Indexes)
		}
		if include := tu.Indexes[0].Include; (to == translate.SQLServer) != slices.Equal(include, []string{"amount"}) {
			t.Errorf("%s: include %v", to, include)
		}
		if tu.Partition != "" {
			t.Errorf("%s: a small table partitioned by %s", to, tu.Partition)
		}
	}
}

func TestALargeTableIsKeptForScanning(t *testing.T) {
	pg := tables.Tune(orders, reads, stats(tables.Large), translate.Postgres)
	if last := pg.Indexes[len(pg.Indexes)-1]; last.Method != "brin" || !slices.Equal(pg.Order, []string{"placed"}) {
		t.Errorf("large Postgres: %+v", pg)
	}
	if huge := tables.Tune(orders, reads, stats(tables.Huge), translate.Postgres); huge.Partition != "placed" {
		t.Errorf("huge Postgres not partitioned: %+v", huge)
	}
	ms := tables.Tune(orders, reads, stats(tables.Large), translate.SQLServer)
	if last := ms.Indexes[len(ms.Indexes)-1]; last.Method != "columnstore" || !slices.Contains(last.Columns, "amount") {
		t.Errorf("large SQL Server: %+v", ms)
	}
}

func TestClickHouseReplacesChangedRowsAndSortsTheRest(t *testing.T) {
	tu := tables.Tune(orders, reads, stats(tables.Large), translate.ClickHouse)
	if !tu.Updates() || !slices.Equal(tu.Key, []string{"id"}) || tu.Partition != "placed" {
		t.Errorf("changing rows: %+v", tu)
	}
	if !slices.Equal(tu.Compact, []string{"region", "status"}) {
		t.Errorf("compact %v", tu.Compact)
	}
	var methods []string
	for _, ix := range tu.Indexes {
		methods = append(methods, ix.Method+":"+strings.Join(ix.Columns, ","))
	}
	if !slices.Equal(methods, []string{"bloom_filter:region", "bloom_filter:status", "minmax:placed"}) {
		t.Errorf("skipping indexes %v", methods)
	}
	log := orders
	log.Key = nil
	tu = tables.Tune(log, reads, stats(500), translate.ClickHouse)
	if tu.Updates() || !slices.Equal(tu.Sort, []string{"status", "region", "placed"}) || len(tu.Indexes) != 0 {
		t.Errorf("append-only: %+v", tu)
	}
}

func TestWantedNamesWhatToMeasure(t *testing.T) {
	distinct, date := tables.Wanted(orders, reads)
	if date != "placed" || !slices.Equal(distinct[:4], []string{"region", "status", "customer_id", "placed"}) {
		t.Errorf("distinct %v date %q", distinct, date)
	}
}

func TestUsesOfResolvesAliases(t *testing.T) {
	u, err := translate.Read("SELECT o.amount FROM sales.orders o JOIN customers c ON c.id = o.customer_id WHERE region = 'x'",
		translate.Postgres)
	if err != nil {
		t.Fatal(err)
	}
	got := tables.UsesOf(u, "orders")
	want := []tables.Use{{Column: "amount", Role: translate.Selected}, {Column: "customer_id", Role: translate.Joined}}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v — an unqualified column is ambiguous with two tables", got, want)
	}
}
