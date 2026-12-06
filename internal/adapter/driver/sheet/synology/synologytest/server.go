// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A stand-in for Synology's Spreadsheet API container.

/*
Package synologytest is a stand-in for the synology/spreadsheet-api container,
answering in the shapes its OpenAPI document (3.4.1) gives: authorize, the
spreadsheet's sheets, each sheet's cell styles, and revoke.

It checks the account and the DSM host it was told to sign in to, and counts
the sessions left open, so a test can see a client sign out.
*/
package synologytest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Server is the stand-in.
type Server struct {
	*httptest.Server
	User, Password, Host string

	mu       sync.Mutex
	sessions map[string]bool
	n        int
	books    map[string]map[string][][]any
	order    map[string][]string
	reads    int
}

// New starts a stand-in that accepts one account signing in to one DSM host.
func New(user, password, host string) *Server {
	s := &Server{User: user, Password: password, Host: host, sessions: map[string]bool{},
		books: map[string]map[string][][]any{}, order: map[string][]string{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	return s
}

// Put makes a spreadsheet readable: tab titles in order, each with its rows.
// A cell is a string, bool, float64, time.Time (a DATE) or nil.
func (s *Server) Put(id string, titles []string, tabs map[string][][]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.books[id], s.order[id] = tabs, titles
}

// Open is how many sessions are signed in and not revoked.
func (s *Server) Open() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sessions)
}

// Reads counts spreadsheet reads.
func (s *Server) Reads() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reads
}

// Expire ends every session, as a DSM restart does.
func (s *Server) Expire() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions = map[string]bool{}
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/spreadsheets/authorize":
		s.authorize(w, r)
		return
	case !s.signedIn(r):
		http.Error(w, `{"message":"Unauthorized"}`, http.StatusUnauthorized)
		return
	case r.URL.Path == "/spreadsheets/authorize/token/revoke":
		s.mu.Lock()
		delete(s.sessions, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		s.mu.Unlock()
		_, _ = w.Write([]byte(`{"success":true}`))
		return
	}
	rest, _ := strings.CutPrefix(r.URL.Path, "/spreadsheets/")
	id, rng, styled := strings.Cut(rest, "/styles/")
	s.mu.Lock()
	book, ok := s.books[id]
	order := s.order[id]
	s.mu.Unlock()
	if !ok {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"Permission denied","status":"Forbidden","code":403}`))
		return
	}
	if !styled {
		s.mu.Lock()
		s.reads++
		s.mu.Unlock()
		writeJSON(w, sheets(order, book))
		return
	}
	title := rng[:strings.LastIndex(rng, "!")]
	writeJSON(w, map[string]any{"range": rng, "rows": styleRows(book[title])})
}

func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	var b struct{ Username, Password, Host, Protocol string }
	_ = json.NewDecoder(r.Body).Decode(&b)
	if b.Username != s.User || b.Password != s.Password || b.Host != s.Host || b.Protocol != "https" {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}
	s.mu.Lock()
	s.n++
	tok := fmt.Sprintf("syno-token-%d", s.n)
	s.sessions[tok] = true
	s.mu.Unlock()
	writeJSON(w, map[string]string{"token": tok, "host": b.Host})
}

func (s *Server) signedIn(r *http.Request) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
}

func sheets(order []string, book map[string][][]any) map[string]any {
	var out []any
	for i, t := range order {
		cols := 26
		out = append(out, map[string]any{
			"properties": map[string]any{"title": t, "sheetId": "sh_" + strconv.Itoa(i+1), "index": i},
			"rowCount":   max(len(book[t]), 100), "colCount": cols,
		})
	}
	return map[string]any{"id": "x", "properties": map[string]any{"title": "Book"}, "sheets": out}
}

// styleRows writes cells as the API does: a literal's value under
// userEnteredValue only, a date as a serial with a DATE format.
func styleRows(rows [][]any) []any {
	var out []any
	for _, row := range rows {
		var vals []any
		for _, v := range row {
			vals = append(vals, styleCell(v))
		}
		out = append(out, map[string]any{"values": vals})
	}
	return out
}

func styleCell(v any) map[string]any {
	switch v := v.(type) {
	case nil:
		return map[string]any{}
	case time.Time:
		days := v.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)).Hours() / 24
		return map[string]any{"userEnteredValue": days, "formattedValue": v.Format("2006/01/02"),
			"effectiveFormat": map[string]any{"numberFormat": map[string]any{"type": "DATE", "pattern": "yyyy/mm/dd"}}}
	case string:
		if strings.HasPrefix(v, "=") {
			// A formula: what it came to is the effective value. The stand-in
			// knows one, which is enough to tell the two fields apart.
			return map[string]any{"userEnteredValue": v, "effectiveValue": 42.0}
		}
	}
	return map[string]any{"userEnteredValue": v}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
