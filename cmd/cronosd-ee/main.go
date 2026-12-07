// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Command cronosd-ee is the Enterprise Edition build of the cronos server.

/*
Command cronosd-ee is the Enterprise Edition build of the cronos server.

The same server as cmd/cronosd — the same assembly, from the same package —
with ee/ imported for its side effects, so its implementations replace the
defaults at init time before anything reads a seam.

It printed two names and exited before this, which made every seam in
internal/extension a thing nobody could run.
*/
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/gsoultan/cronos/internal/platform/boot"
	"github.com/gsoultan/cronos/internal/platform/build"

	_ "github.com/gsoultan/cronos/ee"
)

func main() {
	// A newer release this server installed takes over here, before anything
	// is read: it is the one that should read it.
	boot.Launch("cronosd-ee", "cronos-ee")

	// The same flag as cronosd, and it says "ee" so the two are told apart in
	// a paste. Which of them is running decides whether SSO exists at all.
	wanted := flag.Bool("version", false, "print the build and exit")
	flag.Parse()
	if *wanted {
		fmt.Println(build.Full() + " ee")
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
		log.Error("cronosd-ee stopped", "err", err)
		os.Exit(1)
	}
}
