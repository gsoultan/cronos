// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for spreadsheet sources through the registry.

//go:build duckdb

package registry_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/google"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/google/googletest"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/synology/synologytest"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/platform/secret"
)

const sheetID = "1AbCdEfGhIjKlMnOpQrStUvWxYz0123456789"

func sheetRegistry(t *testing.T, g *googletest.Server) *registry.Registry {
	t.Helper()
	// The key arrives as a sealed secret would: by reference, resolved here.
	reg, err := registry.New([]definition.DataSource{{
		Name: "budget", Driver: definition.DriverGoogleSheets,
		URI:         "https://docs.google.com/spreadsheets/d/" + sheetID + "/edit",
		Credentials: "${secret:budget_credentials}",
	}}, secret.Map{"budget_credentials": g.Key}, quiet())
	if err != nil {
		t.Fatal(err)
	}
	reg.UseGoogle(google.Options{API: g.URL})
	t.Cleanup(func() { reg.Close() })
	if why := reg.Unavailable(); len(why) > 0 {
		t.Fatalf("the spreadsheet would not register: %v", why)
	}
	return reg
}

// A Google Sheets source, a dataset over one of its tabs, a report's query:
// the path a report takes, ending in the sheet's numbers.
func TestADatasetReadsAGoogleSheet(t *testing.T) {
	g := googletest.New()
	defer g.Close()
	g.Put(sheetID, googletest.Grid(map[string][][]any{
		"Orders": {{"Region", "Amount"}, {"EU", 100.0}, {"US", 25.0}, {"EU", 50.0}},
	}))
	reg := sheetRegistry(t, g)

	ds := definition.Dataset{
		Name:    "orders",
		Sources: []definition.SourceRef{{Ref: "budget"}},
		Query:   "SELECT region, SUM(amount) AS total FROM budget.orders GROUP BY region",
		Fields: []definition.Field{
			{Name: "region", Type: "string", Role: definition.Dimension},
			{Name: "total", Type: "number", Role: definition.Measure},
		},
	}
	ctx := context.Background()
	engine, err := reg.Engine(ctx, ds)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := engine.Builder.Build(ds, nil, principal.Principal{})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := engine.Executor.Execute(ctx, plan)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string]float64{}
	for rows.Next() {
		var region string
		var total float64
		if err := rows.Scan(&region, &total); err != nil {
			t.Fatal(err)
		}
		got[region] = total
	}
	if got["EU"] != 150 || got["US"] != 25 {
		t.Fatalf("totals = %v", got)
	}
	// A second report within the refresh reads the copy, not Google.
	if _, err := reg.Engine(ctx, ds); err != nil || g.Reads.Load() != 1 {
		t.Fatalf("reads = %d, err = %v", g.Reads.Load(), err)
	}
}

// The Test button reads the sheet, and an unshared one names the address.
func TestProbingAnUnsharedSheetNamesTheAccount(t *testing.T) {
	g := googletest.New()
	defer g.Close()
	reg := sheetRegistry(t, g)
	if _, err := reg.Probe(context.Background(), "budget"); err == nil ||
		!strings.Contains(err.Error(), g.Email) {
		t.Fatalf("probe = %v", err)
	}
	g.Put(sheetID, googletest.Grid(map[string][][]any{"A": {{"x"}}}))
	if _, err := reg.Probe(context.Background(), "budget"); err != nil {
		t.Fatalf("probe after sharing = %v", err)
	}
}

// A Synology Office spreadsheet, through the registry, ending in its numbers,
// both ways it can be read; and the federation signs out of DSM when it closes.
func TestADatasetReadsASynologyOfficeSheet(t *testing.T) {
	const officeID = "rLEyyVwkqWABsmKFrn1OiRXogFCTFIAO"
	for name, way := range map[string]func(s *synologytest.Server) (uri, creds string){
		"spreadsheet api": func(s *synologytest.Server) (string, string) {
			return "https://nas.acme.lan:5001/oo/r/" + officeID,
				"username=reports;password=s3cret;api=" + s.URL + ";dsm=https://nas.acme.lan:5001"
		},
		"synology drive": func(s *synologytest.Server) (string, string) {
			return s.URL + "/oo/r/" + officeID, "username=reports;password=s3cret;dsm=" + s.URL
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := synologytest.New("reports", "s3cret", "nas.acme.lan:5001")
			defer s.Close()
			s.Put(officeID, []string{"Stock"}, map[string][][]any{
				"Stock": {{"Item", "Qty"}, {"Bolt", 12.0}, {"Nut", 30.0}},
			})
			uri, creds := way(s)
			reg, err := registry.New([]definition.DataSource{{
				Name: "stock", Driver: definition.DriverSynologyOffice,
				URI: uri, Credentials: "${secret:stock_credentials}",
			}}, secret.Map{"stock_credentials": creds}, quiet())
			if err != nil {
				t.Fatal(err)
			}
			ds := definition.Dataset{
				Name:    "stock",
				Sources: []definition.SourceRef{{Ref: "stock"}},
				Query:   "SELECT SUM(qty) AS qty FROM stock.stock",
				Fields:  []definition.Field{{Name: "qty", Type: "number", Role: definition.Measure}},
			}
			ctx := context.Background()
			engine, err := reg.Engine(ctx, ds)
			if err != nil {
				t.Fatal(err)
			}
			plan, _ := engine.Builder.Build(ds, nil, principal.Principal{})
			rows, err := engine.Executor.Execute(ctx, plan)
			if err != nil {
				t.Fatal(err)
			}
			var qty float64
			for rows.Next() {
				_ = rows.Scan(&qty)
			}
			rows.Close()
			if qty != 42 {
				t.Fatalf("qty = %v", qty)
			}
			if _, err := reg.Probe(ctx, "stock"); err != nil {
				t.Fatalf("probe: %v", err)
			}
			reg.Close()
			if s.Open() != 0 {
				t.Fatalf("%d DSM sessions left open", s.Open())
			}
		})
	}
}

/*
An edit reaches a report nobody ran: the sweep reads the sheet again on its
refresh, in the background, so the next query — even on an engine taken
before the edit — sees it without itself waiting on Google.
*/
func TestTheSweepKeepsASheetCurrentBetweenReports(t *testing.T) {
	g := googletest.New()
	defer g.Close()
	g.Put(sheetID, googletest.Grid(map[string][][]any{"Orders": {{"Amount"}, {10.0}}}))
	reg, err := registry.New([]definition.DataSource{{
		Name: "budget", Driver: definition.DriverGoogleSheets,
		URI:         "https://docs.google.com/spreadsheets/d/" + sheetID + "/edit",
		Credentials: "${secret:budget_credentials}",
		// Below the floor a definition may ask for, which only a test can.
		Refresh: definition.Duration(50 * time.Millisecond),
	}}, secret.Map{"budget_credentials": g.Key}, quiet())
	if err != nil {
		t.Fatal(err)
	}
	reg.UseGoogle(google.Options{API: g.URL})
	registry.SweepEvery(reg, 20*time.Millisecond)
	defer reg.Close()

	ds := definition.Dataset{
		Name: "orders", Sources: []definition.SourceRef{{Ref: "budget"}},
		Query:  "SELECT SUM(amount) AS total FROM budget.orders",
		Fields: []definition.Field{{Name: "total", Type: "number", Role: definition.Measure}},
	}
	ctx := context.Background()
	engine, err := reg.Engine(ctx, ds)
	if err != nil {
		t.Fatal(err)
	}
	total := func() float64 {
		plan, _ := engine.Builder.Build(ds, nil, principal.Principal{})
		rows, err := engine.Executor.Execute(ctx, plan)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var v float64
		for rows.Next() {
			_ = rows.Scan(&v)
		}
		return v
	}
	if v := total(); v != 10 {
		t.Fatalf("total = %v", v)
	}
	g.Put(sheetID, googletest.Grid(map[string][][]any{"Orders": {{"Amount"}, {10.0}, {32.0}}}))
	deadline := time.Now().Add(3 * time.Second)
	for total() != 42 {
		if time.Now().After(deadline) {
			t.Fatalf("the edit never arrived: total = %v", total())
		}
		time.Sleep(20 * time.Millisecond)
	}
}
