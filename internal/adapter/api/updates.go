// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// UpdatesAPI serves /v1/platform/updates: which cronos is running, whether a
// newer one is out, and what installs by itself.

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gsoultan/cronos/internal/app/update"
	"github.com/gsoultan/cronos/internal/core/identity"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/release"
)

// Updates is what the API may ask of the update use case.
type Updates interface {
	Status(ctx context.Context) (update.Status, error)
	Check(ctx context.Context) (update.Check, error)
	SetPolicy(ctx context.Context, p release.Policy, by string) error
	Apply(ctx context.Context, by, version string) (update.Rollout, error)
}

/*
UpdatesAPI has the same door as PlatformAPI: one check at the top, 404 to
anybody who is not a platform administrator.

The version a deployment runs is the platform's business and nobody else's.
A project administrator who could read it could read which advisories this
deployment has not patched yet, and one who could change the policy could
choose when every other customer's server restarts.
*/
type UpdatesAPI struct {
	updates Updates
	auth    Principals
	// users confirms an install with the password of whoever asked for it;
	// nil where nobody signs in with one.
	users Confirmer
	log   *slog.Logger
}

// Confirmer finds who a session belongs to, and checks their password.
type Confirmer interface {
	Users
	User(ctx context.Context, id string) (identity.User, error)
}

// NewUpdatesAPI wires the handler.
func NewUpdatesAPI(u Updates, a Principals, users Confirmer, log *slog.Logger) *UpdatesAPI {
	return &UpdatesAPI{updates: u, auth: a, users: users, log: log}
}

// applyRequest is the confirmation dialog: the version shown, and the
// password of the person pressing Install.
type applyRequest struct {
	Version  string `json:"version"`
	Password string `json:"password"`
}

// ServeHTTP checks the permission once and then dispatches.
func (h *UpdatesAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pr, ok := h.auth.Principal(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}
	if !pr.CanAdminPlatform() {
		fail(w, http.StatusNotFound, "No such endpoint.")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/v1/platform/updates")
	switch {
	case rest == "" && r.Method == http.MethodGet:
		h.status(w, r)
	case rest == "/check" && r.Method == http.MethodPost:
		c, err := h.updates.Check(r.Context())
		if err != nil {
			h.log.Error("could not record an update check", "err", err)
			fail(w, http.StatusInternalServerError, "Could not check for updates.")
			return
		}
		audit(r.Context(), h.log, pr, ActionUpdateCheck, "", Allowed, nil)
		send(w, http.StatusOK, c)
	case rest == "/policy" && r.Method == http.MethodPut:
		var p release.Policy
		if err := decodeJSON(w, r, &p); err != nil {
			fail(w, http.StatusBadRequest, "Send mode, from, hours and zone.")
			return
		}
		if err := h.updates.SetPolicy(r.Context(), p, pr.Subject); err != nil {
			h.refuse(w, err)
			return
		}
		audit(r.Context(), h.log, pr, ActionUpdatePolicy, p.Mode, Allowed, nil)
		h.status(w, r)
	case rest == "/apply" && r.Method == http.MethodPost:
		h.apply(w, r, pr)
	default:
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
	}
}

/*
apply starts a rollout, once the person has typed their password again.

Again, because a session left open on a laptop is the cheapest way into this
button, and the button restarts every server the deployment has. The version
is the one the page showed: if a check since found another, the person is
told rather than given something they did not read about.
*/
func (h *UpdatesAPI) apply(w http.ResponseWriter, r *http.Request, pr principal.Principal) {
	var in applyRequest
	if err := decodeJSON(w, r, &in); err != nil || in.Version == "" {
		fail(w, http.StatusBadRequest, "Send the version to install and your password.")
		return
	}
	by := pr.Subject
	if h.users != nil {
		// A session carries who, not their address: the address is looked up
		// to check the password the way a sign-in does.
		u, err := h.users.User(r.Context(), pr.Subject)
		if err == nil {
			by = u.Email
			_, err = h.users.Authenticate(r.Context(), u.Email, in.Password)
		}
		if err != nil {
			audit(r.Context(), h.log, pr, ActionUpdateApply, in.Version, Refused, nil)
			fail(w, http.StatusForbidden, "That password is not right.")
			return
		}
	}
	ro, err := h.updates.Apply(r.Context(), by, in.Version)
	switch {
	case errors.Is(err, update.ErrBusy):
		fail(w, http.StatusConflict, "An update is already in progress.")
		return
	case errors.Is(err, update.ErrInvalid):
		fail(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), update.ErrInvalid.Error()+"\n"))
		return
	case err != nil:
		h.log.Error("could not start an update", "err", err)
		fail(w, http.StatusInternalServerError, "Could not start the update.")
		return
	}
	audit(r.Context(), h.log, pr, ActionUpdateApply, in.Version, Allowed, nil)
	send(w, http.StatusAccepted, ro)
}

func (h *UpdatesAPI) status(w http.ResponseWriter, r *http.Request) {
	st, err := h.updates.Status(r.Context())
	if err != nil {
		h.log.Error("could not read the update status", "err", err)
		fail(w, http.StatusInternalServerError, "Could not read the update status.")
		return
	}
	send(w, http.StatusOK, st)
}

func (h *UpdatesAPI) refuse(w http.ResponseWriter, err error) {
	if errors.Is(err, update.ErrInvalid) {
		fail(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), update.ErrInvalid.Error()+"\n"))
		return
	}
	h.log.Error("could not change the update policy", "err", err)
	fail(w, http.StatusInternalServerError, "Could not save the policy.")
}
