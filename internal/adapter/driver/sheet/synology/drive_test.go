// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for reading through Synology Drive.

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

// driveSource reads through DSM itself: credentials with no api.
func driveSource(s *synologytest.Server, password string) definition.DataSource {
	return definition.DataSource{Name: "stock", Driver: definition.DriverSynologyOffice,
		URI:         s.URL + "/oo/r/" + id + "#tid=1",
		Credentials: "username=reports;password=" + password + ";dsm=" + s.URL}
}

func openDrive(t *testing.T, src definition.DataSource) synology.Reader {
	t.Helper()
	r, err := synology.Open(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.(*synology.Drive); !ok {
		t.Fatalf("credentials without api opened a %T", r)
	}
	return r
}

func TestDriveReadsEveryTabWithItsTypes(t *testing.T) {
	s := stocked(t)
	r := openDrive(t, driveSource(s, "s3cret"))
	defer r.Close()
	tabs, err := r.Tabs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tabs) != 2 || tabs[0].Title != "Q1 Sales" || tabs[1].Title != "Blank" {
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

// One sign-in serves every refresh, and Close ends it.
func TestDriveKeepsOneSessionAndClosesIt(t *testing.T) {
	s := stocked(t)
	r := openDrive(t, driveSource(s, "s3cret"))
	for range 3 {
		if _, err := r.Tabs(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if s.Open() != 1 || s.Reads() != 3 {
		t.Fatalf("open = %d, reads = %d", s.Open(), s.Reads())
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if s.Open() != 0 {
		t.Fatalf("%d sessions left open", s.Open())
	}
}

// DSM ends sessions — a restart, an admin — and the next read signs in again.
func TestDriveSignsInAgainWhenDSMEndsTheSession(t *testing.T) {
	s := stocked(t)
	r := openDrive(t, driveSource(s, "s3cret"))
	defer r.Close()
	if _, err := r.Tabs(context.Background()); err != nil {
		t.Fatal(err)
	}
	s.Expire()
	if _, err := r.Tabs(context.Background()); err != nil {
		t.Fatalf("after expiry: %v", err)
	}
}

func TestDriveSaysWhyItCannotRead(t *testing.T) {
	s := stocked(t)
	r := openDrive(t, driveSource(s, "wrong"))
	if _, err := r.Tabs(context.Background()); err == nil || !strings.Contains(err.Error(), "password") {
		t.Errorf("wrong password: %v", err)
	}
	src := driveSource(s, "s3cret")
	src.URI = s.URL + "/oo/r/AAAAAAAAAAAAAAAAAAAA"
	r = openDrive(t, src)
	defer r.Close()
	if _, err := r.Tabs(context.Background()); err == nil || !strings.Contains(err.Error(), "reports") {
		t.Errorf("unshared: %v — should name the account to share it with", err)
	}
}

// Credentials naming the container still read through it.
func TestOpenChoosesTheContainerWhenCredentialsNameIt(t *testing.T) {
	s := stocked(t)
	r, err := synology.Open(source(s, "s3cret"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, ok := r.(*synology.Client); !ok {
		t.Fatalf("credentials with api opened a %T", r)
	}
}
