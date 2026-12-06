// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for sendView: an open screen told "unchanged" in a header.

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gsoultan/cronos/internal/app/run"
)

func TestAScreenHoldingTheSameViewIsToldUnchanged(t *testing.T) {
	view := run.View{Title: "Stock", Live: 30, Blocks: []run.Block{{Kind: "stat", Value: "42"}}}

	rec := httptest.NewRecorder()
	sendView(rec, httptest.NewRequest(http.MethodPost, "/v1/reports/stock", nil), view)
	tag := rec.Header().Get("ETag")
	if rec.Code != http.StatusOK || tag == "" || rec.Body.Len() == 0 {
		t.Fatalf("first ask: %d, tag %q, %d bytes", rec.Code, tag, rec.Body.Len())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("a report must never be kept by a cache in between")
	}

	again := httptest.NewRequest(http.MethodPost, "/v1/reports/stock", nil)
	again.Header.Set("If-None-Match", tag)
	rec = httptest.NewRecorder()
	sendView(rec, again, view)
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Fatalf("same view: %d with %d bytes, want 304 and nothing", rec.Code, rec.Body.Len())
	}

	changed := view
	changed.Blocks = []run.Block{{Kind: "stat", Value: "43"}}
	rec = httptest.NewRecorder()
	sendView(rec, again, changed)
	if rec.Code != http.StatusOK || rec.Header().Get("ETag") == tag {
		t.Fatalf("changed view: %d, tag %q", rec.Code, rec.Header().Get("ETag"))
	}
}
