// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Command cronos-worker serves a platform's projects to their viewers from a
// machine of its own.

/*
Command cronos-worker runs a worker.

	CRONOS_PLATFORM=https://cronos.example.com CRONOS_ENROLL=cwe_… cronos-worker

It enrolls once with the token, keeps its key in CRONOS_WORKER_DIR, dials the
platform every thirty seconds, and serves each organization it is given from a
process of that organization's own. `cronos-worker serve` is how it starts one
of those: the same server cronosd is, configured by the worker, and not meant
to be run by hand.

Like cronosd, it must not reach github.com/gsoultan/cronos/ee.
*/
package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/gsoultan/cronos/internal/platform/boot"
	"github.com/gsoultan/cronos/internal/platform/build"
	"github.com/gsoultan/cronos/internal/platform/selfupdate"
	"github.com/gsoultan/cronos/internal/platform/workerd"
)

func main() {
	// The release this worker installed from its platform takes over here.
	// Not for `serve`: an organization's process is started by the worker
	// with the binary the worker already is.
	if len(os.Args) == 1 {
		selfupdate.Launch(workerd.Layout(workerDir()), workerd.Binary, build.Version())
	}
	wanted := flag.Bool("version", false, "print the build and exit")
	flag.Parse()
	if *wanted {
		fmt.Println(build.Full())
		return
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if flag.Arg(0) == "serve" {
		if err := boot.Serve(log); err != nil {
			log.Error("organization process stopped", "err", err)
			os.Exit(1)
		}
		return
	}
	cfg, err := workerd.FromEnv()
	if err == nil {
		err = workerd.Run(cfg, log)
	}
	if errors.Is(err, workerd.ErrRestart) {
		err = selfupdate.Relaunch()
	} else if err != nil && selfupdate.OnProbation() {
		log.Error("the new release did not start; going back to the previous one", "err", err)
		selfupdate.Return(workerd.Layout(workerDir()), build.Version(), err.Error())
	}
	if err != nil {
		log.Error("cronos-worker stopped", "err", err)
		os.Exit(1)
	}
}

// workerDir is CRONOS_WORKER_DIR, read before the configuration is.
func workerDir() string {
	if d := os.Getenv("CRONOS_WORKER_DIR"); d != "" {
		return d
	}
	return "/var/lib/cronos-worker"
}
