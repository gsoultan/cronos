// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// portal serves the viewing portal at a worker's addresses.

package workerd

import (
	"bytes"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

/*
A viewer opens dashboard.mulford.id in a browser and gets the portal, which
talks to the API at the same address.

The portal is built once, for the platform, with the platform's API baked in.
Rather than a second build per address, the page is told at the moment it is
served: a line before </head> that says the API is this address and this is a viewing
address, so it shows reports and hides building them.
*/
const runtime = `<script>window.__CRONOS__={"api":location.origin,"viewer":true}</script>`

// portal serves dir, and index.html, told it is a viewer's, for any path that
// is not a file: the portal's own routes.
func portal(dir string) http.Handler {
	if dir == "" {
		return nil
	}
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + r.URL.Path)
		if clean != "/" && clean != "/index.html" {
			if info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(clean))); err == nil && !info.IsDir() {
				files.ServeHTTP(w, r)
				return
			}
		}
		index(w, dir)
	})
}

func index(w http.ResponseWriter, dir string) {
	page, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		http.Error(w, "The portal is not installed on this worker.", http.StatusNotFound)
		return
	}
	at := bytes.Index(page, []byte("</head>"))
	if at < 0 {
		at = 0
	}
	var out bytes.Buffer
	out.Write(page[:at])
	out.WriteString(runtime)
	out.Write(page[at:])
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// The page names no asset by a hash a deploy changes, so it is never kept.
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(out.Bytes())
}

// api says whether a path is the API's rather than the portal's.
func api(p string) bool {
	return p == "/v1" || strings.HasPrefix(p, "/v1/")
}
