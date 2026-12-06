// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for workers.go and workerlink.go.

package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/app/fleet"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// as is a Principals that answers with one fixed principal.
type as struct {
	pr principal.Principal
	ok bool
}

func (a as) Principal(*http.Request) (principal.Principal, bool) { return a.pr, a.ok }

var fleetDBs int

func newFleet(t *testing.T) *fleet.Service {
	t.Helper()
	fleetDBs++
	db, err := sql.Open("sqlite", fmt.Sprintf("file:fleet-%d?mode=memory&cache=shared", fleetDBs))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s := sqlstore.New(db, sqlstore.Question)
	if err := s.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return fleet.New(s)
}

func call(h http.Handler, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	mux := http.NewServeMux()
	mux.Handle("/v1/platform/workers", h)
	mux.Handle("/v1/platform/workers/{id}", h)
	mux.Handle("/v1/platform/workers/{id}/enrollment", h)
	mux.Handle("/v1/worker/", h)
	mux.ServeHTTP(w, r)
	return w
}

// A project administrator cannot list, add or point workers: what a worker
// serves is the one thing that decides which organization's data sits on it.
func TestOnlyAPlatformAdministratorSeesWorkers(t *testing.T) {
	f := newFleet(t)
	projectAdmin := principal.Principal{Subject: "usr_ada", OrgID: "mulford", ProjectID: "main",
		ProjectRole: principal.ProjectAdmin, Member: true}
	h := api.NewWorkersAPI(f, as{pr: projectAdmin, ok: true}, quiet())

	for _, m := range []string{http.MethodGet, http.MethodPost} {
		w := call(h, m, "/v1/platform/workers", `{"name":"x","serves":[]}`, nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s by a project admin answered %d", m, w.Code)
		}
	}
	if w := call(api.NewWorkersAPI(f, as{}, quiet()), http.MethodGet, "/v1/platform/workers", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("without a session: %d", w.Code)
	}
}

func TestAWorkerIsAddedEnrolledAndChecksIn(t *testing.T) {
	f := newFleet(t)
	ops := principal.Principal{Subject: "usr_ops", Platform: true}
	admin := api.NewWorkersAPI(f, as{pr: ops, ok: true}, quiet())
	link := api.NewWorkerLink(f, quiet())

	w := call(admin, http.MethodPost, "/v1/platform/workers", `{"name":"impack-aws","serves":[
		{"org":"impack","project":"main","host":"Dashboard.Impack-Pratama.com"},
		{"org":"mulford","project":"main","host":"dashboard.mulford.id"}]}`, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("add: %d %s", w.Code, w.Body)
	}
	var added struct {
		Worker struct {
			ID     string `json:"id"`
			Serves []struct{ Host string }
		}
		EnrollToken string
	}
	_ = json.Unmarshal(w.Body.Bytes(), &added)
	if added.Worker.Serves[0].Host != "dashboard.impack-pratama.com" {
		t.Fatalf("host kept as typed: %+v", added.Worker.Serves)
	}

	w = call(link, http.MethodPost, "/v1/worker/enroll", `{"token":"`+added.EnrollToken+`"}`, nil)
	var enrolled struct{ Key string }
	_ = json.Unmarshal(w.Body.Bytes(), &enrolled)
	if w.Code != http.StatusOK || enrolled.Key == "" {
		t.Fatalf("enroll: %d %s", w.Code, w.Body)
	}
	if w := call(link, http.MethodPost, "/v1/worker/enroll", `{"token":"`+added.EnrollToken+`"}`, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("token spent twice: %d", w.Code)
	}

	w = call(link, http.MethodPost, "/v1/worker/hello", "", map[string]string{
		"Authorization": "Bearer " + enrolled.Key, "Cronos-Worker-Version": "1.4.0"})
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "dashboard.mulford.id") {
		t.Fatalf("hello: %d %s", w.Code, w.Body)
	}
	w = call(admin, http.MethodGet, "/v1/platform/workers/"+added.Worker.ID, "", nil)
	if !strings.Contains(w.Body.String(), `"online":true`) || !strings.Contains(w.Body.String(), `"version":"1.4.0"`) {
		t.Fatalf("after hello the console says %s", w.Body)
	}
}

// A person's session is not a worker key, and a worker key is not a session.
func TestTheWorkerLinkOpensOnlyForAWorkerKey(t *testing.T) {
	link := api.NewWorkerLink(newFleet(t), quiet())
	for _, auth := range []string{"", "Bearer eyJhbGciOi.portal.session", "Bearer cwk_madeup"} {
		w := call(link, http.MethodPost, "/v1/worker/hello", "", map[string]string{"Authorization": auth})
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%q answered %d", auth, w.Code)
		}
	}
}

func TestAnAddressCannotBeTakenFromAnotherProject(t *testing.T) {
	f := newFleet(t)
	admin := api.NewWorkersAPI(f, as{pr: principal.Principal{Platform: true}, ok: true}, quiet())
	_ = call(admin, http.MethodPost, "/v1/platform/workers",
		`{"name":"a","serves":[{"org":"impack","project":"main","host":"dashboard.impack-pratama.com"}]}`, nil)
	w := call(admin, http.MethodPost, "/v1/platform/workers",
		`{"name":"b","serves":[{"org":"mulford","project":"main","host":"dashboard.impack-pratama.com"}]}`, nil)
	if w.Code != http.StatusConflict {
		t.Fatalf("answered %d %s", w.Code, w.Body)
	}
}
