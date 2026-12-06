// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// CORS allows an allow-listed set of host origins to call the API.

package api

import (
	"net/http"
	"slices"
)

// CORS allows an allow-listed set of host origins to call the API.
//
// An allow-list and never a wildcard. `Access-Control-Allow-Origin: *` on an
// endpoint that reads an Authorization header means any page on the internet
// can make an authenticated request with a token it managed to obtain — and
// embed tokens live in host pages, where they are obtainable.
type CORS struct {
	origins []string
	next    http.Handler
}

// allowedMethods is every method any handler in this package answers.
//
// Kept as one string rather than assembled from the mux, because the mux
// registers patterns and not methods — each handler decides for itself, in a
// switch, and there is nothing to enumerate at run time. There is in the
// source, and cors_methods_test.go reads it: PUT was answered by two handlers
// and missing from here.
const allowedMethods = "GET, HEAD, POST, PUT, PATCH, DELETE, OPTIONS"

// NewCORS wraps next, permitting exactly these origins.
func NewCORS(origins []string, next http.Handler) *CORS {
	return &CORS{origins: origins, next: next}
}

func (c *CORS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && slices.Contains(c.origins, origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		// Echoing the origin means the response varies by it, and a shared
		// cache that misses this serves one customer's headers to another.
		w.Header().Add("Vary", "Origin")
		// If-None-Match and ETag are how an open screen asks "anything new?"
		// and is told no in a header; see sendView. Exposing ETag also hands
		// the portal's editor the version a definition was read at, which it
		// sends back as If-Match so a save cannot overwrite someone else's —
		// so If-Match is allowed with it, or every save is refused before it
		// leaves the browser.
		w.Header().Set("Access-Control-Allow-Headers", "authorization, content-type, if-match, if-none-match")
		w.Header().Set("Access-Control-Expose-Headers", "ETag")
		// Every method the API answers. Three times now a method has been
		// added to a handler and not to this line, and the failure is the same
		// each time: the browser refuses the request before sending it, and
		// the caller sees a network error from a server that would have
		// answered. Nothing in the type system connects the two, so the list
		// is named once and checked against the handlers' own source in
		// cors_methods_test.go.
		w.Header().Set("Access-Control-Allow-Methods", allowedMethods)
		w.Header().Set("Access-Control-Max-Age", "600")
	}

	if r.Method == http.MethodOptions {
		// Answered whether or not the origin was allowed: a preflight that
		// 404s is indistinguishable from a server that is down, and the
		// difference matters to whoever is debugging their integration.
		w.WriteHeader(http.StatusNoContent)
		return
	}
	c.next.ServeHTTP(w, r)
}
