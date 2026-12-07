// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// How a server becomes a newer build, and goes back when the newer one fails.

package boot

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gsoultan/cronos/internal/app/update"
	"github.com/gsoultan/cronos/internal/core/release"
	"github.com/gsoultan/cronos/internal/platform/build"
	"github.com/gsoultan/cronos/internal/platform/config"
	"github.com/gsoultan/cronos/internal/platform/selfupdate"
)

// edition is which binary this is and which archive carries it, set by main.
var edition = struct{ binary, project string }{"cronosd", "cronos"}

// restarts carries a rollout's request to drain and become the staged build:
// the backup the rollout took, for the next build not to take another.
var restarts = make(chan string, 1)

// schemaMoved is set once this process has changed the store's schema, after
// which going back to the previous build is no longer possible: it would
// refuse the newer schema.
var schemaMoved atomic.Bool

/*
brokenOnPurpose, set at link time only, makes a build fail where a migration
would, before changing anything: how scripts/live-update.sh proves that a
release which cannot start goes back to the one before it. Empty in every
release; nothing at run time can set it.
*/
var brokenOnPurpose string

// errRestart is Serve's answer when it drained to restart into a release.
type errRestart struct{ backup string }

func (errRestart) Error() string { return "restarting into the new release" }

/*
Launch, called by main first of all, becomes the staged release when there is
a newer one. binary is the file in the archive (cronosd, cronosd-ee) and
project the archive's name (cronos, cronos-ee).

Only for the server itself: `cronosd -version` answers for the file that was
run, and a backup from a shell needs no newer build.
*/
func Launch(binary, project string) {
	edition.binary, edition.project = binary, project
	if len(os.Args) > 1 {
		return
	}
	selfupdate.Launch(selfupdate.In(config.StateDir()), binary, build.Version())
}

/*
Run serves, and handles the two ways an update ends a serve: a restart into
the staged build, and a new build that failed to start going back to the one
it came from.

It goes back only while the schema is as the previous build left it. Once a
migration has applied, the previous build would refuse the store, so this one
stays and fails loudly; the backup the rollout took is the way back, and the
console and the docs say how.
*/
func Run(log *slog.Logger) error {
	err := Serve(log)
	var r errRestart
	if errors.As(err, &r) {
		log.Info("handing over to the new release")
		return selfupdate.Relaunch(BackupTaken + "=" + r.backup)
	}
	if err != nil && selfupdate.OnProbation() {
		if schemaMoved.Load() {
			log.Error("the new release changed the store and then failed; it cannot go back by itself — restore the backup to run the previous release",
				"err", err)
			return err
		}
		log.Error("the new release did not start; going back to the previous one", "err", err)
		selfupdate.Return(selfupdate.In(config.StateDir()), build.Version(), err.Error())
	}
	return err
}

// host is the update.Applier for a server installed on a host.
type host struct {
	layout  selfupdate.Layout
	self    update.Instance
	started time.Time
}

func newHost(state string) *host {
	h := &host{layout: selfupdate.In(state), started: time.Now().UTC()}
	name, _ := os.Hostname()
	h.self = update.Instance{ID: instanceID(state), Host: name, Version: build.Version(),
		How: selfupdate.How(state), Started: h.started}
	return h
}

func (h *host) Self() update.Instance { return h.self }

func (h *host) Archive(version string) (string, string) {
	v, _ := release.Parse(version)
	return release.Release{Version: v}.Archive(edition.project, goruntime.GOOS, goruntime.GOARCH), edition.binary
}

func (h *host) Stage(ctx context.Context, version, archive string, data, sums []byte) error {
	h.layout.Forget(version)
	if err := h.layout.Stage(ctx, version, edition.binary, archive, data, sums); err != nil {
		return err
	}
	return h.layout.SetCurrent(version)
}

func (h *host) Restart(backup string) {
	select {
	case restarts <- backup:
	default:
	}
}

/*
state is what this server's heartbeat says about it.

A build that went back says so until it restarts, with why: that is what halts
the rollout and what the console shows. A new build is on probation until it
has served for update.ProbationFor; then it marks itself good, so a crash
later is an ordinary crash and not a reason to stop launching it.
*/
func (h *host) state() (string, string) {
	if why := os.Getenv(selfupdate.Returned); why != "" {
		return update.Returned, why
	}
	if !selfupdate.OnProbation() {
		return update.Serving, ""
	}
	if time.Since(h.started) < update.ProbationFor {
		return update.Probation, ""
	}
	if !h.layout.Good(build.Version()) {
		_ = h.layout.MarkGood(build.Version())
	}
	return update.Serving, ""
}

// instanceID is kept in the state directory, so it survives restarts and a
// rollout recognises the server it moved when it comes back.
func instanceID(state string) string {
	path := filepath.Join(state, "instance-id")
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) > 0 {
		return strings.TrimSpace(string(b))
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	id := hex.EncodeToString(b)
	if err := os.MkdirAll(state, 0o755); err == nil {
		_ = os.WriteFile(path, []byte(id+"\n"), 0o644)
	}
	return id
}
