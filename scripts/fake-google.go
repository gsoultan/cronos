// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A stand-in Google for scripts/live-sheets.sh, serving one spreadsheet.

//go:build ignore

package main

import (
	"os"
	"os/signal"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/google/googletest"
)

// Writes the key to argv[1] and the base URL to argv[2], serves the sheet id
// in argv[3], and swaps the first tab's numbers when argv[4] appears.
func main() {
	g := googletest.New()
	defer g.Close()
	id := os.Args[3]
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	put := func(eu float64) {
		g.Put(id, googletest.Grid(map[string][][]any{
			"Orders": {{"Region", "Amount", "Day"},
				{"EU", eu, day}, {"US", 25.0, day}, {"EU", 50.0, day.AddDate(0, 0, 1)}},
			"Q1 Targets": {{"Region", "Target"}, {"EU", 200.0}, {"US", 30.0}},
		}))
	}
	put(100)
	_ = os.WriteFile(os.Args[1], []byte(g.Key), 0o600)
	_ = os.WriteFile(os.Args[2], []byte(g.URL), 0o600)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	for {
		select {
		case <-stop:
			return
		case <-time.After(200 * time.Millisecond):
			if _, err := os.Stat(os.Args[4]); err == nil {
				put(1000)
			}
		}
	}
}
