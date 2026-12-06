// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that the recorder rolls up, stays bounded and keeps what a failed flush held.

package workload_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/workload"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func sample(fp string, took time.Duration) workload.Sample {
	return workload.Sample{Org: "acme", Project: "finance", Source: "pg", Driver: "postgres",
		Statement: "select ? from " + fp, Started: time.Date(2026, 12, 6, 8, 10, 0, 0, time.UTC), Took: took}
}

func TestSamplesOfOneStatementInOneHourAreOneRollup(t *testing.T) {
	store := &memStore{}
	rec := appwl.NewRecorder(store, quiet)
	for i := 0; i < 500; i++ {
		rec.Record(sample("orders", 30*time.Millisecond))
	}
	rec.Record(sample("refunds", time.Second))
	if err := rec.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.rollups) != 2 || len(store.statements) != 2 {
		t.Fatalf("rollups %d, statements %d — want 2 and 2", len(store.rollups), len(store.statements))
	}
	var runs int64
	for _, r := range store.rollups {
		runs += r.Runs
	}
	if runs != 501 {
		t.Fatalf("runs = %d", runs)
	}
}

func TestTheRecorderIsBoundedAndCountsWhatItDropped(t *testing.T) {
	rec := appwl.NewRecorder(&memStore{}, quiet)
	for i := 0; i < appwl.MaxKeys+25; i++ {
		rec.Record(sample(string(rune('a'+i%26))+time.Duration(i).String(), time.Millisecond))
	}
	if rec.Dropped() != 25 {
		t.Fatalf("dropped %d, want 25 past the bound", rec.Dropped())
	}
}

func TestAFailedFlushKeepsItsRollupsForTheNextOne(t *testing.T) {
	store := &memStore{fail: true}
	rec := appwl.NewRecorder(store, quiet)
	rec.Record(sample("orders", time.Millisecond))
	if err := rec.Flush(context.Background()); err == nil {
		t.Fatal("a failed store reported success")
	}
	rec.Record(sample("orders", time.Millisecond))
	store.fail = false
	if err := rec.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.rollups) != 1 || store.rollups[0].Runs != 2 {
		t.Fatalf("after recovery: %+v", store.rollups)
	}
}
