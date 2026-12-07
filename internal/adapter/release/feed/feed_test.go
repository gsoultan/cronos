// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that the feed reads GitHub's shape and a mirror's relative paths.

package feed

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const listing = `[
 {"tag_name":"v2.2.0","draft":false,"published_at":"2026-12-04T10:00:00Z","body":"notes","html_url":"https://example/v2.2.0",
  "assets":[{"name":"SHA256SUMS","browser_download_url":"files/v2.2.0/SHA256SUMS"},
            {"name":"SHA256SUMS.cosign.bundle","browser_download_url":"files/v2.2.0/SHA256SUMS.cosign.bundle"}]},
 {"tag_name":"v2.3.0","draft":true,"assets":[]},
 {"tag_name":"nightly","draft":false,"assets":[]},
 {"tag_name":"v2.1.2","draft":false,"assets":[{"name":"x","browser_download_url":"javascript:alert(1)"}]}
]`

func TestAMirrorsStaticFileIsReadLikeGitHub(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(listing))
	}))
	defer srv.Close()

	got, err := New(srv.URL + "/mirror/releases.json").Releases(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want v2.2.0 and v2.1.2 (no draft, no tag that is not a version), got %d", len(got))
	}
	if !got[0].Installable() || !strings.HasPrefix(got[0].Assets["SHA256SUMS"], srv.URL+"/mirror/files/") {
		t.Errorf("relative asset not resolved against the feed: %v", got[0].Assets)
	}
	if len(got[1].Assets) != 0 || got[1].Installable() {
		t.Errorf("a javascript: link was kept as an asset: %v", got[1].Assets)
	}
}

func TestAFileLargerThanItsLimitIsRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(make([]byte, 2048))
	}))
	defer srv.Close()
	if _, err := New(srv.URL).Fetch(context.Background(), srv.URL, 1024); err == nil {
		t.Fatal("2 KB was accepted under a 1 KB limit")
	}
}
