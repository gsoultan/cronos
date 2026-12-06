// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for spreadsheets held as tables.

//go:build duckdb

package duckdb

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
	"github.com/gsoultan/cronos/internal/core/definition"
)

// fakeSheet answers with whatever tabs it holds, or its error.
type fakeSheet struct {
	mu    sync.Mutex
	tabs  []sheet.Tab
	err   error
	reads int
}

func (f *fakeSheet) Tabs(context.Context) ([]sheet.Tab, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	return f.tabs, f.err
}

func (f *fakeSheet) set(tabs []sheet.Tab, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tabs, f.err = tabs, err
}

func orders(units float64) []sheet.Tab {
	return []sheet.Tab{
		{Title: "Q1 Sales", Rows: [][]any{
			{"Region", "Units", "Day"},
			{"North", units, sheet.Date(time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC))},
			{"South", 4.0, nil},
		}},
		{Title: "Regions", Rows: [][]any{{"Region", "Manager"}, {"North", "Ana"}}},
		{Title: "Blank"},
	}
}

func openWithSheet(t *testing.T, s *fakeSheet, every time.Duration) *Federation {
	t.Helper()
	f, err := Open(context.Background(), map[string]definition.DataSource{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	if err := f.MountSheet(context.Background(), "budget", s, every, 1000); err != nil {
		t.Fatal(err)
	}
	return f
}

func sheetTotals(t *testing.T, f *Federation) (units int64, managers int64) {
	t.Helper()
	err := f.db.QueryRow(`SELECT sum(s.units), count(r.manager)
		FROM budget."q1 sales" s LEFT JOIN budget.regions r USING (region)`).Scan(&units, &managers)
	if err != nil {
		t.Fatal(err)
	}
	return
}

// Every tab is a table in the mount's schema, typed, and joinable to the next.
func TestASpreadsheetIsASchemaOfTypedTables(t *testing.T) {
	f := openWithSheet(t, &fakeSheet{tabs: orders(3)}, time.Hour)
	if units, managers := sheetTotals(t, f); units != 7 || managers != 1 {
		t.Fatalf("units=%d managers=%d", units, managers)
	}
	var typ string
	if err := f.db.QueryRow(`SELECT data_type FROM information_schema.columns
		WHERE table_schema='budget' AND column_name='Day'`).Scan(&typ); err != nil || typ != "DATE" {
		t.Fatalf("Day is %q (%v), want DATE", typ, err)
	}
}

// Fresh reads again only once the copy has aged, and a tab removed from the
// sheet is gone from the schema.
func TestFreshReadsAgainWhenDueAndDropsRemovedTabs(t *testing.T) {
	s := &fakeSheet{tabs: orders(3)}
	f := openWithSheet(t, s, time.Hour)
	s.set(orders(10)[:1], nil)
	if err := f.Fresh(context.Background()); err != nil || s.reads != 1 {
		t.Fatalf("read again before due: reads=%d err=%v", s.reads, err)
	}
	f.sheets[0].next = time.Now().Add(-time.Second)
	if err := f.Fresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = f.db.QueryRow(`SELECT count(*) FROM information_schema.tables WHERE table_schema='budget'`).Scan(&n)
	if n != 1 {
		t.Fatalf("budget holds %d tables, want 1", n)
	}
	var units int64
	_ = f.db.QueryRow(`SELECT sum(units) FROM budget."Q1 Sales"`).Scan(&units)
	if units != 14 {
		t.Fatalf("units = %d, want 14", units)
	}
}

// A sheet that cannot be read keeps serving what it held, and says so.
func TestAFailedRefreshServesTheLastCopy(t *testing.T) {
	s := &fakeSheet{tabs: orders(3)}
	f := openWithSheet(t, s, time.Hour)
	s.set(nil, errors.New("quota"))
	f.sheets[0].next = time.Now().Add(-time.Second)
	if err := f.Fresh(context.Background()); !errors.Is(err, ErrStale) {
		t.Fatalf("err = %v, want ErrStale", err)
	}
	if units, _ := sheetTotals(t, f); units != 7 {
		t.Fatalf("units = %d, want the last copy's 7", units)
	}
}

func TestASheetOverTheRowLimitIsRefused(t *testing.T) {
	f, _ := Open(context.Background(), map[string]definition.DataSource{})
	defer f.Close()
	err := f.MountSheet(context.Background(), "budget", &fakeSheet{tabs: orders(3)}, time.Hour, 1)
	if !errors.Is(err, sheet.ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}
