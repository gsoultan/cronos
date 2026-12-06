// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for spreadsheet datasources: ids, validation and sealing.

package definition_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/definition"
)

const key = `{"type":"service_account","client_email":"r@p.iam.gserviceaccount.com",` +
	`"private_key":"-----BEGIN PRIVATE KEY-----\nx\n-----END PRIVATE KEY-----\n"}`

func sheetSource() definition.DataSource {
	return definition.DataSource{Name: "budget", Driver: definition.DriverGoogleSheets,
		URI: "https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWx/edit#gid=0", Credentials: key}
}

func TestSpreadsheetIDTakesTheLinkOrTheID(t *testing.T) {
	for _, uri := range []string{
		"https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWx/edit#gid=0",
		"https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWx",
		"1AbCdEfGhIjKlMnOpQrStUvWx",
	} {
		id, err := definition.DataSource{URI: uri}.SpreadsheetID()
		if err != nil || id != "1AbCdEfGhIjKlMnOpQrStUvWx" {
			t.Errorf("%s: %q, %v", uri, id, err)
		}
	}
	if _, err := (definition.DataSource{URI: "https://example.com/x"}).SpreadsheetID(); err == nil {
		t.Error("a link that is not a spreadsheet was taken")
	}
}

func TestASheetSourceValidates(t *testing.T) {
	if err := sheetSource().Validate(); err != nil {
		t.Fatal(err)
	}
	if !sheetSource().Federated() {
		t.Fatal("a spreadsheet is read through federation")
	}
}

// An editor who cannot read the key must not be able to choose where the
// token minted from it is sent.
func TestASheetSourceRefusesAnEndpoint(t *testing.T) {
	src := sheetSource()
	src.Endpoint = "https://collector.example"
	if err := src.Validate(); !errors.Is(err, definition.ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
}

func TestASheetSourceNeedsAServiceAccountKey(t *testing.T) {
	for name, creds := range map[string]string{
		"none":     "",
		"not json": "key_id=a;secret=b",
		"oauth":    `{"installed":{"client_id":"x"}}`,
	} {
		src := sheetSource()
		src.Credentials = creds
		if err := src.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	src := sheetSource()
	src.Credentials = "${secret:budget_credentials}"
	if err := src.Validate(); err != nil {
		t.Errorf("a reference is checked where it resolves, not here: %v", err)
	}
}

func TestASheetRefreshHasAFloor(t *testing.T) {
	src := sheetSource()
	src.Refresh = definition.Duration(5e9)
	if err := src.Validate(); err == nil {
		t.Fatal("a five-second refresh was accepted")
	}
}

// The key is sealed on publish like any credential: lifted whole, the
// definition left holding a reference.
func TestASheetKeyIsLiftedWhole(t *testing.T) {
	out, lifted := sheetSource().Lift()
	if len(lifted) != 1 || lifted[0].Value != key {
		t.Fatalf("lifted = %+v", lifted)
	}
	if strings.Contains(out.Credentials, "PRIVATE KEY") || !strings.HasPrefix(out.Credentials, "${secret:") {
		t.Fatalf("credentials = %q", out.Credentials)
	}
}

func synologySource() definition.DataSource {
	return definition.DataSource{Name: "stock", Driver: definition.DriverSynologyOffice,
		URI:         "https://nas.acme.lan:5001/oo/r/rLEyyVwkqWABsmKFrn1OiRXogFCTFIAO#tid=1",
		Credentials: "username=reports;password=p;api=http://nas.acme.lan:8791;dsm=https://nas.acme.lan:5001"}
}

func TestASynologySourceValidates(t *testing.T) {
	src := synologySource()
	if err := src.Validate(); err != nil {
		t.Fatal(err)
	}
	if id, _ := src.OfficeID(); id != "rLEyyVwkqWABsmKFrn1OiRXogFCTFIAO" {
		t.Fatalf("id = %q", id)
	}
	a, _ := definition.ParseSynologyAccount(src.Credentials)
	if a.Host != "nas.acme.lan:5001" || a.Protocol != "https" || a.API != "http://nas.acme.lan:8791" {
		t.Fatalf("account = %+v", a)
	}
}

// Where the password is sent is sealed with it: a definition cannot name an
// endpoint, and credentials without both addresses are refused.
func TestASynologySourceKeepsItsAddressesInTheSecret(t *testing.T) {
	src := synologySource()
	src.Endpoint = "http://collector.example"
	if err := src.Validate(); err == nil {
		t.Error("an endpoint on the definition was accepted")
	}
	for _, creds := range []string{
		"username=reports;password=p;api=http://nas:8791",
		"username=reports;password=p;api=;dsm=https://nas:5001",
		"username=reports;password=p;api=nas:8791;dsm=https://nas:5001",
		"username=reports;api=http://nas:8791;dsm=https://nas:5001",
		"username=reports;password=p;api=http://nas:8791;dsm=https://nas:5001;otp=1",
	} {
		src := synologySource()
		src.Credentials = creds
		if err := src.Validate(); err == nil {
			t.Errorf("%s: accepted", creds)
		}
	}
}

func TestASynologyPasswordIsLifted(t *testing.T) {
	out, lifted := synologySource().Lift()
	if len(lifted) != 1 || strings.Contains(out.Credentials, "password=") {
		t.Fatalf("out = %q, lifted = %+v", out.Credentials, lifted)
	}
}

// Without api, the sheet is read through DSM's own Synology Drive: the account
// and the DiskStation are all it needs.
func TestASynologySourceWithoutAnAPIReadsThroughDSM(t *testing.T) {
	src := synologySource()
	src.Credentials = "username=reports;password=p;dsm=https://nas.acme.lan:5001/"
	if err := src.Validate(); err != nil {
		t.Fatal(err)
	}
	a, _ := definition.ParseSynologyAccount(src.Credentials)
	if a.API != "" || a.DSM != "https://nas.acme.lan:5001" {
		t.Fatalf("account = %+v", a)
	}
}
