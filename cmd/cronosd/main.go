// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Command cronosd is the Business Source License build of the cronos server.

/*
Command cronosd is the Business Source License build of the cronos server.

A main and nothing else: the assembly lives in internal/platform/boot, so the
enterprise binary can run the same server rather than reimplement it. What
differs between the two is one import.

It must not reach github.com/gsoultan/cronos/ee, directly or transitively —
scripts/check-license-boundary.sh checks that against the actual build graph.
*/
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/gsoultan/cronos/internal/platform/boot"
	"github.com/gsoultan/cronos/internal/platform/build"
)

func main() {
	// A newer release this server installed takes over here, before anything
	// is read: it is the one that should read it.
	boot.Launch("cronosd", "cronos")

	/*
	   `cronosd -version`, before anything else.

	   Ahead of reading configuration, because the moment somebody asks which
	   build this is, is usually the moment it will not start — and answering
	   "CRONOS_SIGNING_KEY is required" to a question about a version is how
	   somebody ends up guessing from an image digest.
	*/
	wanted := flag.Bool("version", false, "print the build and exit")
	flag.Parse()
	if *wanted {
		fmt.Println(build.Full())
		return
	}

	// `cronosd backup` and `cronosd restore -confirm FILE`, from a shell on
	// the server.
	if flag.NArg() > 0 {
		if err := boot.Command(flag.Args(), os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "cronosd:", err)
			os.Exit(1)
		}
		return
	}

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := boot.Run(log); err != nil {
		log.Error("cronosd stopped", "err", err)
		os.Exit(1)
	}
}
