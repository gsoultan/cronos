// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A stand-in for Synology's Spreadsheet API container and DSM's web API.

/*
Package synologytest is a stand-in for both ways a Synology Office spreadsheet
is read.

The synology/spreadsheet-api container, answering in the shapes its OpenAPI
document (3.4.1) gives: authorize, the spreadsheet's sheets, each sheet's cell
styles, and revoke. It checks the account and the DSM host it was told to sign
in to.

And DSM itself, at /webapi/entry.cgi: SYNO.API.Auth login and logout,
SYNO.SynologyDrive.Files get for a link, and SYNO.Office.Export download,
which answers with the spreadsheet as an .xlsx workbook.

Either way it counts the sessions left open, so a test can see a client sign
out.
*/
package synologytest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/xlsx/xlsxtest"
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
	if strings.HasPrefix(r.URL.Path, "/webapi/entry.cgi") {
		s.dsm(w, r)
		return
	}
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

// dsm answers DSM web API calls, each a form posted to entry.cgi.
func (s *Server) dsm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	f := r.PostForm
	fail := func(code int) { writeJSON(w, map[string]any{"success": false, "error": map[string]int{"code": code}}) }
	api, method := f.Get("api"), f.Get("method")
	if api == "SYNO.API.Auth" && method == "login" {
		if f.Get("account") != s.User || f.Get("passwd") != s.Password {
			fail(400)
			return
		}
		s.mu.Lock()
		s.n++
		sid := fmt.Sprintf("sid-%d-%s", s.n, f.Get("session"))
		s.sessions[sid] = true
		s.mu.Unlock()
		writeJSON(w, map[string]any{"success": true, "data": map[string]string{"sid": sid}})
		return
	}
	s.mu.Lock()
	sid := f.Get("_sid")
	in := s.sessions[sid]
	s.mu.Unlock()
	if !in {
		fail(119)
		return
	}
	switch api + "." + method {
	case "SYNO.API.Auth.logout":
		s.mu.Lock()
		delete(s.sessions, sid)
		s.mu.Unlock()
		writeJSON(w, map[string]any{"success": true})
	case "SYNO.SynologyDrive.Files.get":
		id, _ := strings.CutPrefix(f.Get("path"), "link:")
		n, ok := s.file(id)
		if !ok {
			fail(105)
			return
		}
		writeJSON(w, map[string]any{"success": true, "data": map[string]any{
			"name": "Stock " + id[:4] + ".osheet", "file_id": n, "permanent_link": id}})
	case "SYNO.Office.Export.download":
		// Only Synology Drive's session may export, as on a real NAS.
		if !strings.HasSuffix(sid, "-SynologyDrive") {
			fail(105)
			return
		}
		book, order, ok := s.byFile(strings.TrimPrefix(f.Get("path"), "id:"))
		if !ok {
			fail(105)
			return
		}
		s.mu.Lock()
		s.reads++
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(xlsxtest.Build(order, workbook(book)))
	default:
		fail(102)
	}
}

// file is the file id of the spreadsheet a link names: its place among the
// spreadsheets put, from 1000.
func (s *Server) file(link string) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.books))
	for id := range s.books {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	i := slices.Index(ids, link)
	return 1000 + i, i >= 0
}

func (s *Server) byFile(fileID string) (map[string][][]any, []string, bool) {
	n, err := strconv.Atoi(fileID)
	if err != nil {
		return nil, nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.books))
	for id := range s.books {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	if n-1000 < 0 || n-1000 >= len(ids) {
		return nil, nil, false
	}
	id := ids[n-1000]
	return s.books[id], s.order[id], true
}

// workbook is a book's cells as the export writes them: a formula as what it
// came to, which the stand-in takes to be 42 as the container does.
func workbook(book map[string][][]any) map[string][][]any {
	out := map[string][][]any{}
	for title, rows := range book {
		var rs [][]any
		for _, row := range rows {
			r := make([]any, len(row))
			for i, v := range row {
				if str, ok := v.(string); ok && strings.HasPrefix(str, "=") {
					v = xlsxtest.Formula{Expr: str[1:], Value: 42}
				}
				r[i] = v
			}
			rs = append(rs, r)
		}
		out[title] = rs
	}
	return out
}
