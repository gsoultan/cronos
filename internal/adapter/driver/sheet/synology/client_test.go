// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the Synology Office client.

package synology_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/synology"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/synology/synologytest"
	"github.com/gsoultan/cronos/internal/core/definition"
)

const id = "rLEyyVwkqWABsmKFrn1OiRXogFCTFIAO"

func source(s *synologytest.Server, password string) definition.DataSource {
	return definition.DataSource{Name: "stock", Driver: definition.DriverSynologyOffice,
		URI:         "https://nas.acme.lan:5001/oo/r/" + id + "#tid=1",
		Credentials: "username=reports;password=" + password + ";api=" + s.URL + ";dsm=https://nas.acme.lan:5001"}
}

func stocked(t *testing.T) *synologytest.Server {
	s := synologytest.New("reports", "s3cret", "nas.acme.lan:5001")
	t.Cleanup(s.Close)
	s.Put(id, []string{"Q1 Sales", "Blank"}, map[string][][]any{
		"Q1 Sales": {{"Region", "Units", "Day", "Calc"},
			{"EU", 3.0, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), "=A1*2"}},
	})
	return s
}

func TestTabsReadsEveryTabWithItsTypes(t *testing.T) {
	s := stocked(t)
	c, err := synology.New(source(s, "s3cret"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	tabs, err := c.Tabs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tabs) != 2 || tabs[0].Title != "Q1 Sales" {
		t.Fatalf("tabs = %+v", tabs)
	}
	row := tabs[0].Rows[1]
	if row[0] != "EU" || row[1] != 3.0 || row[3] != 42.0 {
		t.Fatalf("row = %#v — a formula should read as what it came to", row)
	}
	if d, ok := row[2].(sheet.Date); !ok || time.Time(d).Day() != 1 {
		t.Fatalf("date = %#v", row[2])
	}
}

// A DSM restart ends the session the token is tied to; the next read signs in
// again rather than failing every report until somebody restarts cronos.
func TestAnExpiredTokenSignsInAgain(t *testing.T) {
	s := stocked(t)
	c, _ := synology.New(source(s, "s3cret"), nil)
	defer c.Close()
	if _, err := c.Tabs(context.Background()); err != nil {
		t.Fatal(err)
	}
	s.Expire()
	if _, err := c.Tabs(context.Background()); err != nil {
		t.Fatalf("after DSM forgot the session: %v", err)
	}
}

// Close signs out: a NAS keeps a list of sessions, and one left behind per
// refresh fills it.
func TestCloseEndsTheSession(t *testing.T) {
	s := stocked(t)
	c, _ := synology.New(source(s, "s3cret"), nil)
	_, _ = c.Tabs(context.Background())
	if s.Open() != 1 {
		t.Fatalf("open = %d", s.Open())
	}
	_ = c.Close()
	if s.Open() != 0 {
		t.Fatalf("open after Close = %d", s.Open())
	}
}

func TestAWrongPasswordSaysWhatToCheck(t *testing.T) {
	s := stocked(t)
	c, _ := synology.New(source(s, "nope"), nil)
	_, err := c.Tabs(context.Background())
	if err == nil || !strings.Contains(err.Error(), "two-factor") || strings.Contains(err.Error(), "nope") {
		t.Fatalf("err = %v", err)
	}
}

func TestAnUnsharedSpreadsheetNamesTheAccount(t *testing.T) {
	s := stocked(t)
	src := source(s, "s3cret")
	src.URI = "OtherSpreadsheetIdThatIsNotShared"
	c, _ := synology.New(src, nil)
	defer c.Close()
	_, err := c.Tabs(context.Background())
	if err == nil || !strings.Contains(err.Error(), "reports") {
		t.Fatalf("err = %v", err)
	}
}
