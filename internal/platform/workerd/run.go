// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Run is the worker: check in, sync each organization, keep its process up,
// and serve the front door until told to stop.

package workerd

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/platformlink"
	"github.com/gsoultan/cronos/internal/core/worker"
	"github.com/gsoultan/cronos/internal/platform/build"
)

// Worker is one running worker.
type Worker struct {
	cfg   Config
	link  *platformlink.Client
	log   *slog.Logger
	front *front
	orgs  map[string]*org
	kids  map[string]*child
}

// Run enrolls if it must, then serves until SIGTERM or SIGINT.
func Run(cfg Config, log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	link, err := platformlink.New(cfg.Platform, build.Version())
	if err != nil {
		return err
	}
	k, err := key(ctx, cfg, link)
	if err != nil {
		return err
	}
	w := &Worker{cfg: cfg, link: link.WithKey(k), log: log, front: newFront(portal(cfg.Portal)),
		orgs: map[string]*org{}, kids: map[string]*child{}}
	if err := w.reopen(ctx); err != nil {
		return err
	}
	server := &http.Server{Addr: cfg.Addr, Handler: w.front, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("worker front door stopped", "err", err)
			stop()
		}
	}()
	log.Info("worker listening", "addr", cfg.Addr, "platform", cfg.Platform, "build", build.Version())
	w.loop(ctx)

	shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
	w.stopAll()
	return nil
}

func (w *Worker) loop(ctx context.Context) {
	for {
		if err := w.sync(ctx); err != nil {
			w.log.Error("sync failed; serving the last copy", "err", err)
			if errors.Is(err, platformlink.ErrUnauthorised) {
				w.log.Error("the platform no longer knows this worker; it has been removed or re-enrolled")
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(w.cfg.Every):
		}
	}
}

// sync checks in, brings each served organization up to date, and drops any
// organization this worker no longer serves.
func (w *Worker) sync(ctx context.Context) error {
	me, err := w.link.Hello(ctx)
	if err != nil {
		return err
	}
	w.front.serve(me.Serves)
	served := orgsOf(me.Serves)
	for _, name := range served {
		if err := w.syncOrg(ctx, name); err != nil {
			w.log.Error("could not sync an organization", "org", name, "err", err)
		}
	}
	for name := range w.orgs {
		if !slices.Contains(served, name) {
			w.drop(name)
		}
	}
	return nil
}

func (w *Worker) syncOrg(ctx context.Context, name string) error {
	o, ok := w.orgs[name]
	if !ok {
		var err error
		if o, err = openOrg(ctx, w.cfg.Dir, name); err != nil {
			return err
		}
		w.orgs[name] = o
	}
	snap, fresh, err := w.link.Snapshot(ctx, name, o.digest)
	if err != nil {
		return err
	}
	reload := false
	if fresh {
		if reload, err = o.apply(ctx, snap); err != nil {
			return err
		}
	}
	if kid := w.kids[name]; kid == nil || kid.exited() || reload {
		return w.restart(ctx, o)
	}
	return nil
}

/*
restart brings up a new process for the organization and only then retires the
old one, so viewers see the new definitions without a gap: the front door
switches to the new process the moment it answers ready.
*/
func (w *Worker) restart(ctx context.Context, o *org) error {
	if len(o.projects) == 0 {
		return nil // nothing synced yet
	}
	next, err := startChild(ctx, w.cfg, o, w.log)
	if err != nil {
		return err
	}
	w.front.route(o.name, next.addr)
	if old := w.kids[o.name]; old != nil {
		go old.stop()
	}
	w.kids[o.name] = next
	return nil
}

/*
drop removes an organization this worker no longer serves: its process stops
and its copy, keys and secrets are deleted from this machine. A worker taken
off Mulford must not keep Mulford's data.
*/
func (w *Worker) drop(name string) {
	w.front.route(name, "")
	if kid := w.kids[name]; kid != nil {
		kid.stop()
	}
	if o := w.orgs[name]; o != nil {
		_ = o.close()
		if err := os.RemoveAll(o.dir); err != nil {
			w.log.Error("could not delete an organization's copy", "org", name, "err", err)
		}
	}
	delete(w.kids, name)
	delete(w.orgs, name)
	w.log.Info("organization no longer served; its copy is deleted", "org", name)
}

// reopen finds the organizations a previous run kept, so one this worker has
// stopped serving while it was down is deleted on the first sync rather than
// left on disk.
func (w *Worker) reopen(ctx context.Context) error {
	entries, err := os.ReadDir(filepath.Join(w.cfg.Dir, "orgs"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		o, err := openOrg(ctx, w.cfg.Dir, e.Name())
		if err != nil {
			return err
		}
		w.orgs[e.Name()] = o
	}
	return nil
}

func (w *Worker) stopAll() {
	for _, kid := range w.kids {
		kid.stop()
	}
	for _, o := range w.orgs {
		_ = o.close()
	}
}

func orgsOf(serves []worker.Serve) []string {
	var out []string
	for _, s := range serves {
		if !slices.Contains(out, s.Org) {
			out = append(out, s.Org)
		}
	}
	return out
}
