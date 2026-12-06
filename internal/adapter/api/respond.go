// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Writing JSON responses and errors, without leaking internal detail to the
// caller.

package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/query"
)

// errorBody is what a failure looks like on the wire.
//
// One field, always the same shape, safe to show a person. The embed component
// puts it straight in front of an end user, so it is written for them and not
// for us.
type errorBody struct {
	Error string `json:"error"`
}

func send(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// A report is per-caller and per-token. Any cache between here and the
	// browser holding one is a cross-tenant leak with extra steps.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

/*
sendView writes a rendered report, or 304 when the caller already has it.

A screen left open asks again every interval and, most of the time, nothing
has changed. It sends the tag of what it holds in If-None-Match; the same tag
means the same figures, to the byte, so the answer is a header and the screen
does not redraw. Not an HTTP cache: Cache-Control stays no-store, and the tag
only ever travels between this caller and this server.
*/
func sendView(w http.ResponseWriter, r *http.Request, view run.View) {
	body, tag := view.Encoded()
	if body == nil {
		send(w, http.StatusOK, view)
		return
	}
	w.Header().Set("ETag", tag)
	w.Header().Set("Cache-Control", "no-store")
	if r.Header.Get("If-None-Match") == tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func fail(w http.ResponseWriter, status int, msg string) {
	send(w, status, errorBody{Error: msg})
}

// plainly strips the sentinel a caller has no use for.
//
// "query: bad argument: \"from\" wants a date as YYYY-MM-DD" is a sentence
// with our package name bolted to the front. The part after it was written for
// the person who typed the value.
func plainly(err error) string {
	msg := err.Error()
	if _, after, ok := strings.Cut(msg, query.ErrBadArgument.Error()+": "); ok {
		return after
	}
	return msg
}

// isCallerError reports whether the failure is one the caller can fix.
//
// Only the query package's argument errors qualify, and that is deliberate:
// they are written about the request rather than about the schema. Everything
// else — a template that will not compile, a driver that refused — describes
// the definition or the database, and neither is the caller's business.
func isCallerError(err error) bool {
	return errors.Is(err, query.ErrBadArgument)
}
