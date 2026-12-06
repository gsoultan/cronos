// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests what Read finds a statement does with its tables' columns, and that
// FINAL is added where Options asks.

package translate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/translate"
)

func TestReadFindsWhatEachColumnIsFor(t *testing.T) {
	u, err := translate.Read(`SELECT c.name, date_trunc('month', o.placed) AS m, SUM(o.amount)
FROM sales.orders o JOIN customers c ON c.id = o.customer_id
WHERE o.region = {{ .params.region }} AND o.placed >= DATE '2026-01-01'
GROUP BY c.name, m ORDER BY m`, translate.Postgres)
	if err != nil {
		t.Fatal(err)
	}
	wantTables := []translate.TableRef{{Name: "sales.orders", Alias: "o"}, {Name: "customers", Alias: "c"}}
	if !slices.Equal(u.Tables, wantTables) {
		t.Errorf("tables %+v, want %+v", u.Tables, wantTables)
	}
	for _, want := range []translate.ColumnRef{
		{Qualifier: "o", Name: "placed", Role: translate.Bucketed},
		{Qualifier: "o", Name: "amount", Role: translate.Measured},
		{Qualifier: "c", Name: "id", Role: translate.Joined},
		{Qualifier: "o", Name: "customer_id", Role: translate.Joined},
		{Qualifier: "o", Name: "region", Role: translate.Filtered},
		{Qualifier: "o", Name: "placed", Role: translate.Ranged},
		{Qualifier: "c", Name: "name", Role: translate.Grouped},
	} {
		if !slices.Contains(u.Columns, want) {
			t.Errorf("missing %+v in %+v", want, u.Columns)
		}
	}
	for _, c := range u.Columns {
		if c.Name == "m" {
			t.Errorf("the alias m was read as a column: %+v", c)
		}
	}
}

func TestFinalIsAddedToTheTablesNamed(t *testing.T) {
	tr, err := translate.TranslateWith(`SELECT o.id FROM orders o JOIN customers c ON c.id = o.cid
WHERE o.id IN (SELECT id FROM orders)`, translate.Postgres, translate.ClickHouse,
		translate.Options{Final: []string{"orders"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(tr.SQL, "FINAL") != 2 || !strings.Contains(tr.SQL, "orders o FINAL") ||
		strings.Contains(tr.SQL, "customers c FINAL") {
		t.Errorf("FINAL in the wrong places:\n%s", tr.SQL)
	}
	pg, _ := translate.TranslateWith("SELECT id FROM orders", translate.MySQL, translate.Postgres,
		translate.Options{Final: []string{"orders"}})
	if strings.Contains(pg.SQL, "FINAL") {
		t.Errorf("FINAL written for Postgres: %s", pg.SQL)
	}
}
