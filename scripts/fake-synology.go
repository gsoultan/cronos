// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A stand-in Synology Spreadsheet API and DSM for scripts/live-synology.sh.

//go:build ignore

package main

import (
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/synology/synologytest"
)

// Writes its URL to argv[1], serves the spreadsheet id in argv[2] to the
// account reports/s3cret on nas.acme.lan:5001, and writes how many DSM
// sessions are open to argv[3] whenever it changes.
func main() {
	s := synologytest.New("reports", "s3cret", "nas.acme.lan:5001")
	defer s.Close()
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	s.Put(os.Args[2], []string{"Stock", "Reorder at"}, map[string][][]any{
		"Stock":      {{"Item", "Qty", "Counted"}, {"Bolt", 12.0, day}, {"Nut", 30.0, day}, {"Bolt", 8.0, day}},
		"Reorder at": {{"Item", "Level"}, {"Bolt", 25.0}, {"Nut", 10.0}},
	})
	_ = os.WriteFile(os.Args[1], []byte(s.URL), 0o600)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	for {
		select {
		case <-stop:
			return
		case <-time.After(100 * time.Millisecond):
			_ = os.WriteFile(os.Args[3], []byte(strconv.Itoa(s.Open())), 0o600)
		}
	}
}
