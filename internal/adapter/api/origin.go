// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Origin labels each request's queries with what asked for them.

package api

import (
	"net/http"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// Origin labels the queries a request runs with what asked for them, read
// from the route: a host page, an author, a send, or a reader in the portal.
//
// By path rather than in each handler, so a route added tomorrow is labelled
// without anybody remembering to.
func Origin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		labelled := r.WithContext(workload.WithOrigin(r.Context(), originOf(r.URL.Path)))
		next.ServeHTTP(w, labelled)
		// The mux records the matched route on the request it was handed,
		// which is the copy; the metrics outside read it off the original.
		r.Pattern = labelled.Pattern
	})
}

func originOf(path string) workload.Origin {
	switch {
	case strings.HasPrefix(path, "/v1/embed/"):
		return workload.Embed
	case strings.HasPrefix(path, "/v1/preview"), strings.HasPrefix(path, "/v1/definitions"):
		return workload.Editor
	case strings.HasSuffix(path, "/send"), strings.HasPrefix(path, "/v1/schedules/"):
		return workload.Schedule
	}
	return workload.Portal
}
