// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for ask.go.

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/app/explain"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/platform/token"
)

// datasetsOnly is a project's definitions with nothing in it but datasets.
type datasetsOnly []definition.Dataset

func (d datasetsOnly) DataSources() []definition.DataSource { return nil }
func (d datasetsOnly) Datasets() []definition.Dataset       { return d }
func (d datasetsOnly) Reports() []definition.Report         { return nil }
func (d datasetsOnly) Schedules() []definition.Schedule     { return nil }

// answers says the same thing to every prompt.
type answers struct{ says string }

func (a answers) Complete(context.Context, explain.Prompt) (string, error) { return a.says, nil }

func askServer(t *testing.T, says string) (http.Handler, *token.Signer) {
	t.Helper()
	ds := definition.Dataset{Name: "sales", Fields: []definition.Field{
		{Name: "region", Type: "string", Role: definition.Dimension},
		{Name: "revenue", Type: "decimal", Role: definition.Measure},
	}}
	signer, err := token.NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	one := &api.One{Org: "acme", ProjectID: "maps", Only: &api.Project{Definitions: datasetsOnly{ds}}}
	return api.Routes(api.Deps{
		Projects: one, Signer: signer, Publish: publish.New(nil, fixedDatasets{"sales": ds}),
		Explains: explain.New(answers{says}), Log: logger(&bytes.Buffer{}),
	}), signer
}

func askFor(h http.Handler, tok string, body map[string]any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(http.MethodPost, "/v1/ask", bytes.NewReader(b))
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAnEditorAsksForAChartAndGetsABlock(t *testing.T) {
	h, s := askServer(t, `{"kind":"chart","title":"Revenue by region","chart":"bar","x":"region","y":"revenue"}`)
	w := askFor(h, portal(t, s, "acme", "editor"), map[string]any{"dataset": "sales", "question": "Which region sells most?"})
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var got struct{ Block definition.Block }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Block.Chart != definition.BarChart || got.Block.X.Field != "region" || got.Block.Y.Field != "revenue" {
		t.Fatalf("block = %+v", got.Block)
	}
}

// Asking is drafting, so it is an author's; and a dataset is looked for only
// in the caller's own project.
func TestOnlyAnAuthorAsksAndOnlyOfTheirOwnDatasets(t *testing.T) {
	h, s := askServer(t, `{"kind":"stat","title":"Revenue","value":"revenue"}`)
	embed, err := s.Mint(token.Claims{Audience: token.Embed, Org: "acme", Project: "maps", Subject: "c-1"}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	q := map[string]any{"dataset": "sales", "question": "Total revenue?"}
	for who, c := range map[string]struct {
		tok  string
		body map[string]any
		want int
	}{
		"a reader":           {portal(t, s, "acme", "viewer"), q, http.StatusForbidden},
		"an embedded page":   {embed, q, http.StatusUnauthorized},
		"another org":        {portal(t, s, "rival", "editor"), q, http.StatusForbidden},
		"a dataset not here": {portal(t, s, "acme", "editor"), map[string]any{"dataset": "hr", "question": "x"}, http.StatusNotFound},
	} {
		if w := askFor(h, c.tok, c.body); w.Code != c.want {
			t.Errorf("%s: %d %s, want %d", who, w.Code, w.Body, c.want)
		}
	}
}

// A model that says the data cannot answer is passed on in its words.
func TestAQuestionTheDataCannotAnswerSaysWhy(t *testing.T) {
	h, s := askServer(t, `{"none":"There is no cost field."}`)
	w := askFor(h, portal(t, s, "acme", "editor"), map[string]any{"dataset": "sales", "question": "What is the margin?"})
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "no cost field") {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
}
