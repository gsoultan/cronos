// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the Google Sheets client.

package google_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/google"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/google/googletest"
	"github.com/gsoultan/cronos/internal/core/definition"
)

const id = "1AbCdEfGhIjKlMnOpQrStUvWxYz0123456789"

func source(g *googletest.Server, uri string) definition.DataSource {
	return definition.DataSource{Name: "budget", Driver: definition.DriverGoogleSheets,
		URI: uri, Credentials: g.Key}
}

func TestTabsReadsEveryTabWithItsTypes(t *testing.T) {
	g := googletest.New()
	defer g.Close()
	g.Put(id, googletest.Grid(map[string][][]any{
		"Orders": {{"Region", "Units", "Day"}, {"North", 3.0, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}},
	}))
	c, err := google.New(source(g, "https://docs.google.com/spreadsheets/d/"+id+"/edit#gid=0"),
		google.Options{API: g.URL})
	if err != nil {
		t.Fatal(err)
	}
	tabs, err := c.Tabs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tabs) != 1 || tabs[0].Title != "Orders" {
		t.Fatalf("tabs = %+v", tabs)
	}
	row := tabs[0].Rows[1]
	if row[0] != "North" || row[1] != 3.0 {
		t.Fatalf("row = %v", row)
	}
	if d, ok := row[2].(sheet.Date); !ok || time.Time(d).Day() != 1 {
		t.Fatalf("date cell = %#v", row[2])
	}
}

// The token is minted once and reused while it lives: a refresh every five
// minutes is not a token request every five minutes.
func TestTabsReusesTheAccessToken(t *testing.T) {
	g := googletest.New()
	defer g.Close()
	g.Put(id, googletest.Grid(map[string][][]any{"A": {{"x"}}}))
	c, _ := google.New(source(g, id), google.Options{API: g.URL})
	for range 3 {
		if _, err := c.Tabs(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if g.Reads.Load() != 3 {
		t.Fatalf("reads = %d", g.Reads.Load())
	}
}

// Unshared is the common failure, and the fix is an address: it is in the error.
func TestAnUnsharedSpreadsheetNamesTheAccountToShareWith(t *testing.T) {
	g := googletest.New()
	defer g.Close()
	c, _ := google.New(source(g, id), google.Options{API: g.URL})
	_, err := c.Tabs(context.Background())
	if err == nil || !strings.Contains(err.Error(), g.Email) {
		t.Fatalf("err = %v, want it to name %s", err, g.Email)
	}
}

func TestATokenURIInClearToAnotherHostIsRefused(t *testing.T) {
	g := googletest.New()
	defer g.Close()
	key := strings.Replace(g.Key, g.URL+"/token", "http://evil.example/token", 1)
	src := source(g, id)
	src.Credentials = key
	if _, err := google.New(src, google.Options{API: g.URL}); err == nil {
		t.Fatal("a plaintext token_uri to another host was accepted")
	}
}
