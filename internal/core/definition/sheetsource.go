// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A spreadsheet datasource: its driver, refresh, id and service account key.

package definition

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// DriverGoogleSheets is the driver a Google Sheets spreadsheet is read with.
const DriverGoogleSheets = "google-sheets"

/*
DefaultRefresh is how long a spreadsheet's copy serves reports before it is
read again, when the source does not say.

Five minutes because a spreadsheet is edited by people, and a person who has
just typed a number and opens the report expects to see it soon rather than
now; and because Google allows a project sixty reads a minute, which a
dashboard that read on every tile would spend on its own.
*/
const DefaultRefresh = 5 * time.Minute

// MinRefresh is the floor: below it the copy is a quota bill with no reader
// who could tell the difference.
const MinRefresh = 30 * time.Second

// RefreshEvery is the refresh interval to actually use.
func (d DataSource) RefreshEvery() time.Duration {
	if d.Refresh > 0 {
		return time.Duration(d.Refresh)
	}
	return DefaultRefresh
}

/*
spreadsheetID is the shape of a Google spreadsheet's id: what sits between
/d/ and the next slash of the URL the browser shows.
*/
var spreadsheetID = regexp.MustCompile(`^[A-Za-z0-9_-]{20,}$`)

/*
SpreadsheetID is the id in a source's uri.

The uri is what somebody pastes, which is the address bar: the whole
`https://docs.google.com/spreadsheets/d/<id>/edit#gid=0`. Asking them to cut the
id out of it is asking them to do by hand what this does, so both are taken.
*/
func (d DataSource) SpreadsheetID() (string, error) {
	uri := strings.TrimSpace(d.URI)
	if spreadsheetID.MatchString(uri) {
		return uri, nil
	}
	_, rest, ok := strings.Cut(uri, "/spreadsheets/d/")
	if ok {
		id, _, _ := strings.Cut(rest, "/")
		id, _, _ = strings.Cut(id, "?")
		id, _, _ = strings.Cut(id, "#")
		if spreadsheetID.MatchString(id) {
			return id, nil
		}
	}
	return "", fmt.Errorf("%w: source %q has uri %q, which is neither a Google Sheets "+
		"link nor a spreadsheet id", ErrInvalid, d.Name, d.URI)
}

/*
validateSheet is what a spreadsheet source must hold to be read.

Endpoint is refused rather than ignored. The credential is sealed, and the
editor who can change a definition is not necessarily anyone who could read
the secret; an endpoint they chose is where the token minted from it, or the
password itself, would be sent. Where Google lives is the operator's setting,
and where a NAS lives is sealed with the password that signs in to it.
*/
func (d DataSource) validateSheet() error {
	switch {
	case d.Endpoint != "":
		return fmt.Errorf("%w: source %q is a spreadsheet and takes no endpoint", ErrInvalid, d.Name)
	case d.Format != "" || d.Region != "":
		return fmt.Errorf("%w: source %q is a spreadsheet and takes no format or region",
			ErrInvalid, d.Name)
	case d.Refresh < 0 || (d.Refresh > 0 && time.Duration(d.Refresh) < MinRefresh):
		return fmt.Errorf("%w: source %q refreshes every %s, and the least is %s",
			ErrInvalid, d.Name, d.Refresh, MinRefresh)
	case d.Credentials == "":
		return fmt.Errorf("%w: source %q has no credentials", ErrInvalid, d.Name)
	}
	if !unresolved(d.URI) {
		if err := d.sheetID(); err != nil {
			return err
		}
	}
	if !unresolved(d.Credentials) {
		if err := d.sheetAccount(); err != nil {
			return fmt.Errorf("source %q: %w", d.Name, err)
		}
	}
	return d.validateLimits()
}

// sheetID checks the uri names a spreadsheet the way this driver addresses one.
func (d DataSource) sheetID() error {
	var err error
	if d.Driver == DriverSynologyOffice {
		_, err = d.OfficeID()
	} else {
		_, err = d.SpreadsheetID()
	}
	return err
}

// sheetAccount checks the credentials are the account this driver signs in as.
func (d DataSource) sheetAccount() error {
	var err error
	if d.Driver == DriverSynologyOffice {
		_, err = ParseSynologyAccount(d.Credentials)
	} else {
		_, err = ParseServiceAccount(d.Credentials)
	}
	return err
}

// ServiceAccount is the part of a Google service account key a read needs.
type ServiceAccount struct {
	Email      string `json:"client_email"`
	PrivateKey string `json:"private_key"`
	KeyID      string `json:"private_key_id"`
	TokenURI   string `json:"token_uri"`
}

/*
ParseServiceAccount reads the JSON key Google's console downloads.

Checked at save, because the alternative is a key with the wrong shape — an
OAuth client file, which is also JSON from the same console — reaching Google
and coming back as invalid_grant, which reads like a revoked key.
*/
func ParseServiceAccount(s string) (ServiceAccount, error) {
	var raw struct {
		Type string `json:"type"`
		ServiceAccount
	}
	if err := json.Unmarshal([]byte(s), &raw); err != nil {
		// The parser's message is not wrapped: it can quote the text it read.
		return ServiceAccount{}, fmt.Errorf(
			"%w: credentials are not a service account key (not JSON)", ErrInvalid)
	}
	switch {
	case raw.Type != "service_account":
		return ServiceAccount{}, fmt.Errorf("%w: credentials are a %q key, want a "+
			"service_account key from Google Cloud's console", ErrInvalid, raw.Type)
	case raw.Email == "" || raw.PrivateKey == "":
		return ServiceAccount{}, fmt.Errorf(
			"%w: the service account key has no client_email or private_key", ErrInvalid)
	}
	return raw.ServiceAccount, nil
}
