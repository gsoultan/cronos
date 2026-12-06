// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a worker's address serves the portal as a viewer's, and the API.

package workerd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/worker"
)

func TestAnAddressServesTheViewingPortalAndTheAPI(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html><head><title>x</title></head></html>"), 0o644)
	os.MkdirAll(filepath.Join(dir, "assets"), 0o755)
	os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("app"), 0o644)

	f := newFront(portal(dir))
	f.serve([]worker.Serve{{Org: "mulford", Project: "main", Host: "dashboard.mulford.test"}})
	f.route("mulford", backend(t, "mulford"))

	get := func(host, p string) (int, string) {
		r := httptest.NewRequest(http.MethodGet, p, nil)
		r.Host = host
		w := httptest.NewRecorder()
		f.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	if _, body := get("dashboard.mulford.test", "/reports/billing"); !strings.Contains(body, `"viewer":true`) ||
		!strings.Contains(body, "<title>x</title>") {
		t.Fatalf("a portal route served %q", body)
	}
	if _, body := get("dashboard.mulford.test", "/assets/app.js"); body != "app" {
		t.Fatalf("an asset served %q", body)
	}
	if _, body := get("dashboard.mulford.test", "/v1/catalog"); body != "mulford" {
		t.Fatalf("the API reached %q", body)
	}
	if code, _ := get("dashboard.elsewhere.test", "/"); code != http.StatusNotFound {
		t.Fatalf("an address nobody serves gave its portal: %d", code)
	}
	if _, body := get("dashboard.mulford.test", "/../../etc/passwd"); strings.Contains(body, "root:") {
		t.Fatal("a path left the portal")
	}
}
