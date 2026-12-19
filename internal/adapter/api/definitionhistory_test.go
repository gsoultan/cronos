// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for definitionhistory.go.

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/platform/token"
)

// keptDataset is a store holding a dataset saved twice.
type keptDataset struct{ oneDocument }

var savedAt = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func (keptDataset) Revisions(_ context.Context, pr principal.Principal, kind, name string) ([]publish.Revision, error) {
	if pr.OrgID != "acme" || kind != "Dataset" || name != "sales" {
		return nil, nil
	}
	return []publish.Revision{
		{Version: "sha256:bbb", At: savedAt.Add(time.Hour), By: "Dewi"},
		{Version: "sha256:aaa", At: savedAt, By: "Ana"},
	}, nil
}

func (keptDataset) AtVersion(_ context.Context, pr principal.Principal, kind, name, version string) ([]byte, error) {
	if pr.OrgID != "acme" || kind != "Dataset" || name != "sales" || version != "sha256:aaa" {
		return nil, publish.ErrNotFound
	}
	return []byte("kind: Dataset\nmetadata: {name: sales}\n"), nil
}

func historyRoutes(t *testing.T) func(role, path string) *httptest.ResponseRecorder {
	t.Helper()
	signer, err := token.NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	h := api.Routes(api.Deps{
		Signer: signer, Log: logger(&bytes.Buffer{}),
		Publish: nobodyPublishes{}, Store: keptDataset{},
	})
	return func(role, path string) *httptest.ResponseRecorder {
		tok, err := signer.Mint(token.Claims{Audience: token.Portal, Role: role,
			Org: "acme", Project: "finance", Subject: "usr_1"}, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
}

// An editor sees every version, newest first, with who saved it, and can read
// the bytes of an earlier one to restore.
func TestAnEditorReadsADefinitionsHistory(t *testing.T) {
	get := historyRoutes(t)
	w := get("editor", "/v1/definitions/dataset/sales/versions")
	var body struct{ Versions []publish.Revision }
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if len(body.Versions) != 2 || body.Versions[0].By != "Dewi" || body.Versions[1].Version != "sha256:aaa" {
		t.Errorf("history reads %+v", body.Versions)
	}
	w = get("editor", "/v1/definitions/Dataset/sales/versions/sha256:aaa")
	if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte("name: sales")) {
		t.Errorf("the earlier version: %d %s", w.Code, w.Body)
	}
	if w = get("editor", "/v1/definitions/Dataset/sales/versions/sha256:zzz"); w.Code != http.StatusNotFound {
		t.Errorf("a version never saved answered %d", w.Code)
	}
}

// A viewer reads reports, not what their SQL used to say.
func TestAViewerCannotReadADefinitionsHistory(t *testing.T) {
	get := historyRoutes(t)
	for _, path := range []string{
		"/v1/definitions/Dataset/sales/versions",
		"/v1/definitions/Dataset/sales/versions/sha256:aaa",
	} {
		if w := get("viewer", path); w.Code != http.StatusNotFound {
			t.Errorf("a viewer got %d from %s: %s", w.Code, path, w.Body)
		}
	}
}
