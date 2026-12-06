// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for reading tabs as typed tables.

package sheet_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
)

func day(y int, m time.Month, d int) sheet.Date {
	return sheet.Date(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}

func TestShapeTypesEachColumnByEveryCellInIt(t *testing.T) {
	tab := sheet.Tab{Title: "Orders", Rows: [][]any{
		{},
		{"Region", "Units", "Price", "Paid", "Day", "At", "Note"},
		{"North", 3.0, 9.5, true, day(2026, 12, 1), day(2026, 12, 1), "ok"},
		{"South", 4.0, 10.0, false, day(2026, 12, 2), time.Date(2026, 12, 2, 9, 30, 0, 0, time.UTC), 7.0},
		{"East", nil, nil, nil, nil, nil, nil},
	}}
	got, err := sheet.Shape(tab, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []sheet.Column{
		{"Region", sheet.Text}, {"Units", sheet.Integer}, {"Price", sheet.Number},
		{"Paid", sheet.Boolean}, {"Day", sheet.DateOnly}, {"At", sheet.Timestamp}, {"Note", sheet.Text},
	}
	if !reflect.DeepEqual(got.Columns, want) {
		t.Fatalf("columns = %v, want %v", got.Columns, want)
	}
	if len(got.Rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(got.Rows))
	}
	if got.Rows[0][1] != int64(3) || got.Rows[1][6] != "7" || got.Rows[2][1] != nil {
		t.Fatalf("values = %v", got.Rows)
	}
	if got.Rows[0][4] != time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) {
		t.Fatalf("date = %v", got.Rows[0][4])
	}
}

// A column with one word in a column of numbers is text, not an error and not
// a null: the sum over it would otherwise be quietly short.
func TestShapeKeepsAMixedColumnAsText(t *testing.T) {
	got, _ := sheet.Shape(sheet.Tab{Rows: [][]any{{"Amount"}, {1.0}, {"n/a"}, {2.5}}}, 0)
	if got.Columns[0].Type != sheet.Text {
		t.Fatalf("type = %s", got.Columns[0].Type)
	}
	if got.Rows[0][0] != "1" || got.Rows[2][0] != "2.5" {
		t.Fatalf("rows = %v", got.Rows)
	}
}

func TestShapeNamesBlankAndRepeatedHeaders(t *testing.T) {
	got, _ := sheet.Shape(sheet.Tab{Rows: [][]any{{"Total", "", "total"}, {1.0, 2.0, 3.0, 4.0}}}, 0)
	var names []string
	for _, c := range got.Columns {
		names = append(names, c.Name)
	}
	want := []string{"Total", "column_2", "total_2", "column_4"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
}

func TestShapeRefusesMoreRowsThanTheLimit(t *testing.T) {
	_, err := sheet.Shape(sheet.Tab{Title: "Big", Rows: [][]any{{"a"}, {1.0}, {2.0}, {3.0}}}, 2)
	if !errors.Is(err, sheet.ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestShapeOfAnEmptyTabHasNoColumns(t *testing.T) {
	got, err := sheet.Shape(sheet.Tab{Title: "Blank", Rows: [][]any{{nil, ""}}}, 0)
	if err != nil || len(got.Columns) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestFromSerialCountsFromTheLotusEpoch(t *testing.T) {
	got := sheet.FromSerial(46362.5)
	want := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("46362.5 = %v, want %v", got, want)
	}
}
