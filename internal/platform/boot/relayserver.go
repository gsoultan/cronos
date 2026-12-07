// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// relayserver is a worker's organization process answering the platform's
// queries for the sources only this worker reaches.

package boot

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/core/worker"
	"github.com/gsoultan/cronos/internal/platform/config"
)

/*
answerRelays listens where cronos-worker told it to, on loopback, for the jobs
the worker collects from the platform.

Not part of the API and not behind the front door: a viewer can never reach
it, and the worker proves it is the worker with a token made for this process
alone. It returns what stops it, and nothing to stop where it was not asked to
listen.
*/
func answerRelays(cfg config.Server, runtimes map[tenant]*runtime, log *slog.Logger) (func(), error) {
	if cfg.RelayAddr == "" || cfg.RelayToken == "" || cfg.Worker == "" {
		return func() {}, nil
	}
	l, err := net.Listen("tcp", cfg.RelayAddr)
	if err != nil {
		return nil, err
	}
	if host, _, _ := net.SplitHostPort(l.Addr().String()); !net.ParseIP(host).IsLoopback() {
		l.Close()
		return nil, errors.New("CRONOS_RELAY_ADDR must be a loopback address")
	}
	srv := &http.Server{Handler: relayHandler(cfg, runtimes, log), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(l) //nolint:errcheck // closed by the returned stop
	log.Info("answering relayed queries", "worker", cfg.Worker, "addr", cfg.RelayAddr)
	return func() { srv.Close() }, nil
}

func relayHandler(cfg config.Server, runtimes map[tenant]*runtime, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given := []byte(r.Header.Get("Cronos-Relay-Token"))
		if r.Method != http.MethodPost || subtle.ConstantTimeCompare(given, []byte(cfg.RelayToken)) != 1 {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		var job worker.Job
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&job); err != nil {
			http.Error(w, "bad job", http.StatusBadRequest)
			return
		}
		answer := answerJob(r.Context(), runtimes, job)
		if answer.Error != "" {
			log.Info("relayed query failed", "org", job.Org, "project", job.Project,
				"source", job.Source, "err", answer.Error)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(answer) //nolint:errcheck // the worker sees a short body
	})
}

// answerJob runs one job against the project's own registry.
func answerJob(ctx context.Context, runtimes map[tenant]*runtime, job worker.Job) worker.Answer {
	rt, ok := runtimes[tenant{org: job.Org, project: job.Project}]
	if !ok || rt.project == nil {
		return worker.Answer{Error: "this worker does not serve " + job.Org + "/" + job.Project}
	}
	reg, ok := rt.project.Probes.(*registry.Registry)
	if !ok || reg == nil || !reg.Answers(job.Source) {
		return worker.Answer{Error: "source " + job.Source + " is not reached through this worker, or would not open here"}
	}
	if job.Kind == worker.KindProbe {
		took, err := reg.Probe(ctx, job.Source)
		return worker.Answer{Took: took, Error: errText(err)}
	}
	return runRelayed(ctx, reg, job)
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
