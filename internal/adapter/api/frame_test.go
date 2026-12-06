// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for frame.go.

package api_test

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

const framePath = "/v1/embed/frame"

func getFrame(h http.Handler, method string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, framePath, nil))
	return rec
}

func TestFrameServesThePageWithTheElement(t *testing.T) {
	rec := getFrame(scriptServer([]byte("export {}")), http.MethodGet)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("Content-Type = %q", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `src="/v1/embed/cronos-embed.js"`) {
		t.Fatal("the page does not load the element from this server")
	}
	if !strings.Contains(body, "window.cronosFrame") {
		t.Fatal("the page has no bridge for the app to call")
	}
}

// A page that can be framed is the iframe path AGENTS.md rules out. In a
// WebView it is the top-level document; anywhere it would be a frame, the
// browser must refuse it.
func TestFrameRefusesToBeFramed(t *testing.T) {
	rec := getFrame(scriptServer([]byte("export {}")), http.MethodGet)
	if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options = %q, want DENY", got)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("CSP %q does not forbid framing", csp)
	}
}

// The policy allows the inline bridge by its hash and nothing else inline. A
// hash that drifted from the script would leave a page that loads and does
// nothing, which is the failure that says least about itself.
func TestFramePolicyAllowsExactlyTheInlineScript(t *testing.T) {
	rec := getFrame(scriptServer([]byte("export {}")), http.MethodGet)
	inline := regexp.MustCompile(`(?s)<script type="module">(.*?)</script>`).FindStringSubmatch(rec.Body.String())
	if inline == nil {
		t.Fatal("no inline module script")
	}
	sum := sha256.Sum256([]byte(inline[1]))
	want := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self' "+want) {
		t.Fatalf("CSP %q does not allow the inline script %s", csp, want)
	}
	if strings.Contains(csp, "script-src 'self' 'unsafe-inline'") {
		t.Fatal("CSP allows any inline script")
	}
}

// The token reaches the page through the bridge. A page that read one from
// its URL would put it in server logs and the WebView's history.
func TestFrameTakesNoTokenFromTheURL(t *testing.T) {
	body := getFrame(scriptServer([]byte("export {}")), http.MethodGet).Body.String()
	for _, s := range []string{"location.search", "location.hash", "URLSearchParams"} {
		if strings.Contains(body, s) {
			t.Fatalf("the page reads %s", s)
		}
	}
}

func TestFrameAnswersOnlyGetAndHead(t *testing.T) {
	h := scriptServer([]byte("export {}"))
	if rec := getFrame(h, http.MethodHead); rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("HEAD = %d with %d bytes", rec.Code, rec.Body.Len())
	}
	if rec := getFrame(h, http.MethodPost); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST = %d, want 405", rec.Code)
	}
}

// Without the element there is nothing for the page to show, so it is not
// mounted — the same as the script it loads.
func TestFrameIsAbsentWithoutTheScript(t *testing.T) {
	if rec := getFrame(scriptServer(nil), http.MethodGet); rec.Code == http.StatusOK {
		t.Fatalf("status = %d without a script, want not 200", rec.Code)
	}
}
