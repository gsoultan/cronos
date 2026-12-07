// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The about API: which build of cronos is answering, for the portal's About page.

package api

import (
	"net/http"

	"github.com/gsoultan/cronos/internal/platform/build"
)

/*
About serves /v1/about.

The portal's About page names the build it is talking to, because "which
version are you on?" is the first question in any report of a problem, and the
person asked is usually not the one who can read a pod's logs or its metrics.

Behind a session like everything else here. A version string is a lookup key
in a list of known vulnerabilities, so it is told to somebody who has signed
in, and not to whoever finds the address.
*/
type About struct {
	auth Principals
}

// NewAbout wires the handler.
func NewAbout(a Principals) *About {
	return &About{auth: a}
}

// ServeHTTP handles GET /v1/about.
func (h *About) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.auth.Principal(r); !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
		return
	}
	send(w, http.StatusOK, map[string]string{"name": "cronos", "version": build.Version()})
}
