// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Compares a copied table with its source, row by row and by report.

package tablecopy_test

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/tablecopy"
	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// kinds are the seeded table's columns, in order.
var kinds = []tables.Kind{tables.Int, tables.Text, tables.Text, tables.Decimal, tables.Int, tables.Bool,
	tables.Date, tables.Timestamp, tables.Text}

// same requires every row of to's table to read as from's does.
func same(t *testing.T, from, to tablecopy.Side, tu tables.Tuning) {
	t.Helper()
	fin := ""
	if to.Database == translate.ClickHouse && tu.Updates() {
		fin = " FINAL"
	}
	want := dump(t, from, finalOf(from.Database))
	got := dump(t, to, fin)
	if !strings.Contains(strings.Join(got, "\n"), "999.99 | ") {
		t.Fatal("the changed row did not arrive")
	}
	if len(got) != len(want) {
		t.Fatalf("%d rows, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("row %d:\n got %s\nwant %s", i, got[i], want[i])
		}
	}
}

func dump(t *testing.T, s tablecopy.Side, fin string) []string {
	t.Helper()
	rows, err := s.DB.QueryContext(context.Background(), "SELECT * FROM "+s.Table+fin+" ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	cells := make([]any, len(kinds))
	ptrs := make([]any, len(cells))
	for i := range cells {
		ptrs[i] = &cells[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		line := make([]string, len(cells))
		for i, v := range cells {
			line[i] = canon(v, kinds[i])
		}
		out = append(out, strings.Join(line, " | "))
	}
	return out
}

// canon writes a value the same way whichever database it came from.
func canon(v any, k tables.Kind) string {
	if v == nil {
		return "NULL"
	}
	if b, ok := v.([]byte); ok {
		v = string(b)
	}
	switch k {
	case tables.Date, tables.Timestamp:
		tm, ok := v.(time.Time)
		if s, isText := v.(string); isText {
			for _, l := range []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999999", "2006-01-02"} {
				if p, err := time.Parse(l, s); err == nil {
					tm, ok = p, true
					break
				}
			}
		}
		if !ok {
			return fmt.Sprintf("?%T %v", v, v)
		}
		if k == tables.Date {
			return tm.Format("2006-01-02")
		}
		return tm.Format("2006-01-02 15:04:05")
	case tables.Bool:
		s := strings.ToLower(fmt.Sprint(v))
		return map[bool]string{true: "1", false: "0"}[s == "1" || s == "true"]
	case tables.Decimal:
		f, _ := strconv.ParseFloat(fmt.Sprint(v), 64)
		return strconv.FormatFloat(f, 'f', 2, 64)
	}
	return fmt.Sprint(v)
}

// finalOf reads a seeded source as its reports do: the seeded ClickHouse
// table is a ReplacingMergeTree.
func finalOf(d translate.Database) string {
	if d == translate.ClickHouse {
		return " FINAL"
	}
	return ""
}

// answers requires the report, translated to each side, to answer the same.
func answers(t *testing.T, from, to tablecopy.Side, tu tables.Tuning) {
	t.Helper()
	src, err := translate.TranslateWith(report, translate.Postgres, from.Database,
		translate.Options{Final: []string{"copy_orders"}})
	if err != nil {
		t.Fatal(err)
	}
	var opts translate.Options
	if tu.Updates() {
		opts.Final = []string{to.Table}
	}
	moved := strings.ReplaceAll(report, "copy_orders", to.Table)
	dst, err := translate.TranslateWith(moved, translate.Postgres, to.Database, opts)
	if err != nil {
		t.Fatal(err)
	}
	want, got := lines(t, from.DB, src.SQL), lines(t, to.DB, dst.SQL)
	if want != got {
		t.Fatalf("the report answered differently on the copy.\n%s\nwant %s\n got %s", dst.SQL, want, got)
	}
}

func lines(t *testing.T, db *sql.DB, q string) string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), q)
	if err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
	defer rows.Close()
	var out []string
	var region string
	var n, qty any
	for rows.Next() {
		if err := rows.Scan(&region, &n, &qty); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%s %v %v", region, canon(n, tables.Decimal), canon(qty, tables.Decimal)))
	}
	return strings.Join(out, "; ")
}
