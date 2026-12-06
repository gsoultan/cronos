// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for previewdocument.go.

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/core/document"
)

/*
A draft on paper: the PDF its paginated output would be, typeset by the bridge
a schedule uses. The bar and the refusals are the on-screen preview's, because
it is the same draft read by the same person.
*/

// paper typesets a document into a line saying what it held: enough to see
// which rows reached the page without needing Typst on the machine.
type paper struct{}

func (paper) Render(_ context.Context, doc document.Document, out io.Writer) error {
	rows := 0
	for _, g := range doc.Groups {
		rows += len(g.Rows)
	}
	_, err := fmt.Fprintf(out, "%%PDF %s rows=%d", doc.Title, rows)
	return err
}

// printed is a draft of the drops with a table to print, under the output
// name and renderer given.
func printed(dataset, renderer string) string {
	return `apiVersion: cronos.dev/v1
kind: Report
metadata: {name: draft, title: Drops this week}
spec:
  dataset: ` + dataset + `
  outputs:
    - name: paper
      renderer: ` + renderer + `
      layout:
        - kind: table
          title: Drops
          columns: [id, parcels]`
}

func printDraft(h http.Handler, tok, report string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]any{"report": report})
	r := httptest.NewRequest(http.MethodPost, "/v1/preview/document", bytes.NewReader(body))
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAnEditorPrintsADraft(t *testing.T) {
	h, s := previewServer(t)
	w := printDraft(h, portal(t, s, "acme", "editor"), printed("drops", "paginated"))
	if w.Code != http.StatusOK {
		t.Fatalf("printing the draft answered %d: %s", w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Errorf("sent as %q, want application/pdf", ct)
	}
	// One person's rows, so nothing between here and the browser keeps it.
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control %q, want no-store", cc)
	}
	if got := w.Body.String(); got != "%PDF Drops this week rows=3" {
		t.Errorf("typeset %q, want the draft's title over its three drops", got)
	}
}

// A draft drawn only on screen has nothing to print, and says so rather than
// typesetting a layout nobody designed for paper.
func TestADraftWithNoPaperHasNothingToPrint(t *testing.T) {
	h, s := previewServer(t)
	w := printDraft(h, portal(t, s, "acme", "editor"), printed("drops", "interactive"))
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "no PDF output") {
		t.Fatalf("a screen-only draft printed: %d %s", w.Code, w.Body)
	}
}

// Refused as the on-screen preview refuses: with the sentence that says what
// to fix, for its author.
func TestADraftIsRefusedOnPaperAsOnScreen(t *testing.T) {
	h, s := previewServer(t)
	w := printDraft(h, portal(t, s, "acme", "editor"), printed("nowhere", "paginated"))
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "nowhere") {
		t.Fatalf("a draft over a missing dataset: %d %s, want 422 naming it", w.Code, w.Body)
	}
}

// Publishing's bar, and the project before the draft: a reader is refused,
// and an editor of another organisation learns neither which datasets exist
// here nor a single row of them — the same 403 whether the dataset is real.
func TestOnlyThisProjectsAuthorsPrintItsDrafts(t *testing.T) {
	h, s := previewServer(t)
	if w := printDraft(h, portal(t, s, "acme", "viewer"), printed("drops", "paginated")); w.Code != http.StatusForbidden {
		t.Errorf("a reader printed a draft: %d %s", w.Code, w.Body)
	}
	if w := printDraft(h, "", printed("drops", "paginated")); w.Code != http.StatusUnauthorized {
		t.Errorf("nobody printed a draft: %d %s", w.Code, w.Body)
	}
	rival := portal(t, s, "rival", "editor")
	for _, dataset := range []string{"drops", "nowhere"} {
		w := printDraft(h, rival, printed(dataset, "paginated"))
		body := w.Body.String()
		if w.Code != http.StatusForbidden || strings.Contains(body, "rows=") || strings.Contains(body, "dataset") {
			t.Errorf("a draft over %q from another project: %d %s, want the same 403 for both", dataset, w.Code, body)
		}
	}
}

// A deployment that cannot typeset says so, rather than failing as though the
// draft were wrong.
func TestNoTypesetterIsSaidPlainly(t *testing.T) {
	h, s := previewServer(t, withoutDocuments)
	w := printDraft(h, portal(t, s, "acme", "editor"), printed("drops", "paginated"))
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("no typesetter answered %d: %s", w.Code, w.Body)
	}
}

func withoutDocuments(p *api.Project) { p.Documents = nil }
