// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for front.go.

package workerd

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// backend answers with its organization's name, so a test can see where a
// request went.
func backend(t *testing.T, name string) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(name))
	}))
	t.Cleanup(s.Close)
	return strings.TrimPrefix(s.URL, "http://")
}

func ask(f *front, host string, hdr map[string]string) (int, string) {
	r := httptest.NewRequest(http.MethodGet, "/v1/reports/sales", nil)
	r.Host = host
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	f.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestTheHostAloneDecidesWhichOrganizationAnswers(t *testing.T) {
	f := newFront(nil)
	f.serve([]worker.Serve{
		{Org: "impack", Project: "main", Host: "dashboard.impack.test"},
		{Org: "mulford", Project: "main", Host: "dashboard.mulford.test"},
	})
	f.route("impack", backend(t, "impack"))
	f.route("mulford", backend(t, "mulford"))

	if _, got := ask(f, "Dashboard.Mulford.Test:443", nil); got != "mulford" {
		t.Fatalf("Mulford's address reached %q", got)
	}
	// Nothing a viewer sends besides the host moves the request.
	_, got := ask(f, "dashboard.mulford.test", map[string]string{
		"X-Forwarded-Host": "dashboard.impack.test", "Cronos-Org": "impack"})
	if got != "mulford" {
		t.Fatalf("a header moved Mulford's request to %q", got)
	}
	if code, _ := ask(f, "dashboard.elsewhere.test", nil); code != http.StatusNotFound {
		t.Fatalf("an address nobody serves answered %d", code)
	}
}

func TestAnOrganizationNotYetUpIsUnavailableNotAnother(t *testing.T) {
	f := newFront(nil)
	f.serve([]worker.Serve{
		{Org: "impack", Project: "main", Host: "dashboard.impack.test"},
		{Org: "mulford", Project: "main", Host: "dashboard.mulford.test"},
	})
	f.route("impack", backend(t, "impack"))
	if code, body := ask(f, "dashboard.mulford.test", nil); code != http.StatusServiceUnavailable || body == "impack" {
		t.Fatalf("Mulford, not started, answered %d %q", code, body)
	}
	f.route("impack", "")
	if code, _ := ask(f, "dashboard.impack.test", nil); code != http.StatusServiceUnavailable {
		t.Fatalf("a dropped organization answered %d", code)
	}
}
