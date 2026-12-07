// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for about.go.

package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/platform/build"
)

// aboutCaller is a session that is either there or not.
type aboutCaller bool

func (c aboutCaller) Principal(*http.Request) (principal.Principal, bool) {
	return principal.Principal{}, bool(c)
}

func TestAboutNamesTheBuildToSomebodySignedIn(t *testing.T) {
	rec := httptest.NewRecorder()
	api.NewAbout(aboutCaller(true)).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/about", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["name"] != "cronos" || got["version"] != build.Version() {
		t.Fatalf("got %v, want cronos at %q", got, build.Version())
	}
}

// A version is a lookup key in a list of known vulnerabilities, so nobody
// without a session is told it.
func TestAboutTellsNobodyWithoutASession(t *testing.T) {
	rec := httptest.NewRecorder()
	api.NewAbout(aboutCaller(false)).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/about", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", rec.Code)
	}
	if body := rec.Body.String(); strings.Contains(body, build.Version()) {
		t.Fatalf("the refusal carries the version: %s", body)
	}
}
