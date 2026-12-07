// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ViewOnly is a worker's API: signing in and reading reports, and nothing that
// changes what the platform manages.

package api

import (
	"net/http"
	"strings"
)

/*
A worker serves viewers. Reports are built, people managed and secrets set on
the platform, and a worker's copy of all of that is replaced by the next sync,
so a write here would be lost within a minute and, worse, would look as though
it had worked.

An allow-list, around the whole mux, for the reason OnlyEnrolment gives: a route
added to cronosd tomorrow is refused on a worker until somebody decides a viewer
needs it there.
*/

// viewable is what a viewer may do on a worker: path prefix, and the methods.
var viewable = []struct {
	path    string
	methods string
	exact   bool
}{
	{"/v1/health", "GET HEAD", true},
	{"/v1/ready", "GET HEAD", true},
	{"/v1/healthz", "GET HEAD", true},
	{"/v1/auth/methods", "GET", true},
	{"/v1/auth/login", "POST", true},
	{"/v1/auth/sessions/end", "POST", true},
	{"/v1/auth/sso/", "GET POST", false},
	{"/v1/auth/project", "POST", true},
	{"/v1/auth/profile", "GET", true},
	// Whether the person has a second factor; setting one up is on the
	// platform, where it is kept.
	{"/v1/auth/factor", "GET", true},
	// Which build is answering, for the About page a viewer can open too.
	{"/v1/about", "GET", true},
	{"/v1/catalog", "GET", true},
	{"/v1/reports/", "GET POST", false},
	{"/v1/embed/", "GET POST OPTIONS", false},
	{"/v1/shares/", "GET POST", false},
}

// ViewOnly refuses everything a viewer does not do.
func ViewOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !viewing(r) {
			fail(w, http.StatusForbidden,
				"This is a viewing address. Building reports, managing people and settings are done on the platform.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func viewing(r *http.Request) bool {
	p := r.URL.Path
	for _, v := range viewable {
		if !strings.Contains(" "+v.methods+" ", " "+r.Method+" ") {
			continue
		}
		if v.exact && p == v.path {
			return true
		}
		if !v.exact && strings.HasPrefix(p, v.path) && reading(p) {
			return true
		}
	}
	return false
}

// reading excludes the writes that sit under readable prefixes: granting a
// report, and creating or revoking a share.
func reading(p string) bool {
	if strings.HasPrefix(p, "/v1/reports/") {
		return !strings.HasSuffix(p, "/grants")
	}
	if strings.HasPrefix(p, "/v1/shares/") {
		return strings.HasSuffix(p, "/open")
	}
	return true
}
