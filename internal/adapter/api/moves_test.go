// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for moves.go: who may move a project's sources, and what each
// failure answers.

package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/app/move"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/tables"
)

// moves answers every step with err, or with what it was asked.
type moves struct{ err error }

func (m moves) Plan(_ context.Context, _ principal.Principal, from, to string) (move.Plan, error) {
	return move.Plan{From: from, To: to}, m.err
}
func (m moves) Copy(context.Context, principal.Principal, string, string, string, string, tables.Tuning) (move.Copied, error) {
	return move.Copied{}, m.err
}
func (m moves) Compare(context.Context, principal.Principal, string, string, string, []string) (move.ReportCheck, error) {
	return move.ReportCheck{}, m.err
}
func (m moves) Move(context.Context, principal.Principal, string, string, []move.Edit, []string) ([]move.Moved, error) {
	return nil, m.err
}
func (m moves) Undo(context.Context, principal.Principal, []move.Moved) ([]move.Moved, error) {
	return nil, m.err
}

func moveStep(t *testing.T, m api.Moving, pr principal.Principal, step string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle("/v1/moves/{step}", api.NewMoves(oneProject{project: &api.Project{Moves: m}}, signedInAs{pr}, slog.Default()))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/moves/"+step, strings.NewReader(`{"from":"shop","to":"lake"}`)))
	return rec
}

func TestMovingIsForAdministrators(t *testing.T) {
	admin := editor()
	admin.ProjectRole = principal.ProjectAdmin
	if rec := moveStep(t, moves{}, editor(), "plan"); rec.Code != http.StatusForbidden {
		t.Errorf("an editor got %d", rec.Code)
	}
	if rec := moveStep(t, moves{}, admin, "plan"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"to":"lake"`) {
		t.Errorf("an administrator got %d %s", rec.Code, rec.Body)
	}
}

func TestAMoveSaysWhoseTheFailureIs(t *testing.T) {
	admin := editor()
	admin.ProjectRole = principal.ProjectAdmin
	for _, c := range []struct {
		step string
		err  error
		want int
	}{
		{"elsewhere", nil, http.StatusNotFound},
		{"apply", fmt.Errorf("dataset %q: %w", "orders", move.ErrStale), http.StatusConflict},
		{"undo", publish.ErrStale, http.StatusConflict},
		{"apply", move.ErrRefused, http.StatusUnprocessableEntity},
		{"copy", tables.ErrUnsupported, http.StatusUnprocessableEntity},
		{"copy", fmt.Errorf("pq: permission denied for schema public"), http.StatusBadGateway},
	} {
		rec := moveStep(t, moves{err: c.err}, admin, c.step)
		if rec.Code != c.want {
			t.Errorf("%s with %v: %d, want %d", c.step, c.err, rec.Code, c.want)
		}
		var body struct{ Error string }
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if c.err != nil && body.Error != c.err.Error() {
			t.Errorf("%s: the reason was not sent whole: %s", c.step, rec.Body)
		}
	}
}
