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
