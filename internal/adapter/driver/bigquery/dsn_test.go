// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for dsn.go.

package bigquery

import (
	"encoding/base64"
	"strings"
	"testing"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

func TestADSNNamesTheProjectDatasetAndCap(t *testing.T) {
	key := `{"type":"service_account","project_id":"acme"}`
	c, err := parse("bigquery://acme-prod/sales?location=EU&maximumBytesBilled=1000000&credentials=" + b64(key))
	if err != nil {
		t.Fatal(err)
	}
	if c.project != "acme-prod" || c.dataset != "sales" || c.location != "EU" || c.maxBytes != 1000000 || string(c.key) != key {
		t.Fatalf("config = %+v", c)
	}
	if c, err := parse("bigquery://acme-prod/sales"); err != nil || c.key != nil {
		t.Fatalf("without a key: %+v %v, want the process's own credentials", c, err)
	}
}

// A key pasted into the query as it is, with its + unencoded, still reads:
// the query decodes the + to a space, and base64 has no spaces of its own.
func TestAKeyPastedUnencodedStillReads(t *testing.T) {
	key := `{"type":"service_account","private_key":">"}`
	raw := b64(key)
	if !strings.Contains(raw, "+") {
		t.Fatalf("%s has no + to lose", raw)
	}
	c, err := parse("bigquery://p/d?credentials=" + raw)
	if err != nil || string(c.key) != key {
		t.Fatalf("key = %q, %v", c.key, err)
	}
}

/*
Only a service account key is taken. Any other credential type is
instructions: an external account names a file or a URL to fetch a token
from, and the DSN is written by whoever may publish a datasource.
*/
func TestOnlyAServiceAccountKeyIsTaken(t *testing.T) {
	for what, v := range map[string]string{
		"an external account": b64(`{"type":"external_account","credential_source":{"file":"/etc/shadow"}}`),
		"an authorized user":  b64(`{"type":"authorized_user"}`),
		"not base64":          "%%%",
		"not JSON":            b64("hello"),
	} {
		if _, err := parse("bigquery://p/d?credentials=" + v); err == nil {
			t.Errorf("%s was accepted", what)
		}
	}
}

// A DSN that is wrong says how it should look and never repeats itself: it
// can hold a key.
func TestABadDSNSaysWhatItShouldBeAndNotWhatItWas(t *testing.T) {
	for _, dsn := range []string{
		"postgres://p/d", "bigquery:///d", "bigquery://p", "bigquery://p/d/x",
		"bigquery://p/d?maximumBytesBilled=lots", "bigquery://p/d?credURL=/etc/passwd",
	} {
		_, err := parse(dsn + "&secret-marker")
		if err == nil {
			_, err = parse(dsn)
		}
		if err == nil {
			t.Errorf("%q was accepted", dsn)
			continue
		}
		if strings.Contains(err.Error(), "secret-marker") || strings.Contains(err.Error(), "/etc/passwd") {
			t.Errorf("%q: the error repeats the dsn: %v", dsn, err)
		}
	}
}
