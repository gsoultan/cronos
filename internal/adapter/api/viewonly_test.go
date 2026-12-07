// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a worker's address reads reports and refuses everything managed.

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAWorkerAnswersViewersAndRefusesWhatThePlatformManages(t *testing.T) {
	reached := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	h := ViewOnly(reached)
	cases := []struct {
		method, path string
		allowed      bool
	}{
		{"GET", "/v1/health", true},
		{"POST", "/v1/auth/login", true},
		{"GET", "/v1/auth/sso/start", true},
		{"POST", "/v1/auth/project", true},
		{"GET", "/v1/catalog", true},
		{"GET", "/v1/about", true},
		{"POST", "/v1/about", false},
		{"GET", "/v1/reports/billing", true},
		{"POST", "/v1/reports/billing/rows", true},
		{"POST", "/v1/reports/billing/send", true},
		{"GET", "/v1/embed/reports/billing", true},
		{"GET", "/v1/shares/shr_1/open", true},

		{"POST", "/v1/definitions", false},
		{"DELETE", "/v1/definitions/Report/billing", false},
		{"PUT", "/v1/secrets/mapbox-token", false},
		{"GET", "/v1/secrets", false},
		{"GET", "/v1/people", false},
		{"POST", "/v1/groups", false},
		{"PUT", "/v1/reports/billing/grants", false},
		{"POST", "/v1/shares", false},
		{"DELETE", "/v1/shares/shr_1", false},
		{"POST", "/v1/auth/factor/start", false},
		{"POST", "/v1/auth/password", false},
		{"GET", "/v1/platform/workers", false},
		{"POST", "/v1/datasources/warehouse/test", false},
		{"POST", "/v1/preview", false},
		{"DELETE", "/v1/reports/billing", false},
		{"GET", "/v1/a-route-added-tomorrow", false},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		got := rec.Code != http.StatusForbidden
		if got != c.allowed {
			t.Errorf("%s %s: allowed %v, want %v (status %d)", c.method, c.path, got, c.allowed, rec.Code)
		}
	}
}
