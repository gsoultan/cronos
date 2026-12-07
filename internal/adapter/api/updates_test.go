// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for updates.go: who may see the version and change the policy.

package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/app/update"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/release"
)

type fakeUpdates struct{ policy release.Policy }

func (f *fakeUpdates) Status(context.Context) (update.Status, error) {
	return update.Status{Running: "v2.1.0", Policy: f.policy}, nil
}
func (f *fakeUpdates) Check(context.Context) (update.Check, error) {
	return update.Check{Running: "v2.1.0"}, nil
}
func (f *fakeUpdates) SetPolicy(_ context.Context, p release.Policy, _ string) error {
	if p.Mode != release.Manual {
		return update.ErrInvalid
	}
	f.policy = p
	return nil
}

func updatesCall(pr principal.Principal, method, path, body string) *httptest.ResponseRecorder {
	h := api.NewUpdatesAPI(&fakeUpdates{}, as{pr: pr, ok: true}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	mux := http.NewServeMux()
	for _, p := range []string{"/v1/platform/updates", "/v1/platform/updates/check", "/v1/platform/updates/policy"} {
		mux.Handle(p, h)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

// A project's own administrator learns nothing, not even that the page exists.
func TestAProjectAdministratorCannotSeeTheVersion(t *testing.T) {
	admin := principal.Principal{Subject: "a", OrgID: "o", ProjectID: "p", ProjectRole: principal.ProjectAdmin, OrgRole: principal.OrgOwner}
	for _, c := range [][2]string{{"GET", "/v1/platform/updates"}, {"POST", "/v1/platform/updates/check"},
		{"PUT", "/v1/platform/updates/policy"}} {
		if w := updatesCall(admin, c[0], c[1], `{"mode":"manual"}`); w.Code != http.StatusNotFound {
			t.Errorf("%s %s: %d, want 404", c[0], c[1], w.Code)
		}
	}
}

func TestThePlatformAdministratorReadsChecksAndSetsThePolicy(t *testing.T) {
	owner := principal.Principal{Subject: "o", Platform: true}
	if w := updatesCall(owner, "GET", "/v1/platform/updates", ""); w.Code != 200 ||
		!strings.Contains(w.Body.String(), `"running":"v2.1.0"`) {
		t.Errorf("status: %d %s", w.Code, w.Body)
	}
	if w := updatesCall(owner, "POST", "/v1/platform/updates/check", ""); w.Code != 200 {
		t.Errorf("check: %d", w.Code)
	}
	if w := updatesCall(owner, "PUT", "/v1/platform/updates/policy",
		`{"mode":"manual","from":2,"hours":2,"zone":"UTC"}`); w.Code != 200 {
		t.Errorf("policy: %d %s", w.Code, w.Body)
	}
	if w := updatesCall(owner, "PUT", "/v1/platform/updates/policy",
		`{"mode":"every","from":2,"hours":2,"zone":"UTC","extra":1}`); w.Code != 400 {
		t.Errorf("a policy with an unknown field: %d, want 400", w.Code)
	}
}
