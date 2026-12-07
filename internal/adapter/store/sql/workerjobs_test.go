// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for workerjobs.go, driven through fleet's relay as the platform and a
// worker use it.

package sql_test

import (
	"context"
	"errors"
	"testing"
	"time"

	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/app/fleet"
	"github.com/gsoultan/cronos/internal/core/worker"
)

func TestAQueryReachesTheWorkerAndItsAnswerComesBack(t *testing.T) {
	both(t, aQueryReachesTheWorker)
}

func aQueryReachesTheWorker(t *testing.T, store *sqlstore.Store) {
	ctx := context.Background()
	f := fleet.New(store)
	relay := fleet.NewRelay(store, f)
	w, token, _ := f.Add(ctx, "mulford-office", []worker.Serve{mulford}, "usr_root")
	_, key, _ := f.Enroll(ctx, token)
	other, otherToken, _ := f.Add(ctx, "impack-aws", []worker.Serve{impack}, "usr_root")
	_, otherKey, _ := f.Enroll(ctx, otherToken)

	job := worker.Job{Org: "mulford", Project: "main", Source: "erp", Kind: worker.KindQuery, SQL: "SELECT 1"}
	f.Add(ctx, "mulford-spare", []worker.Serve{mulford}, "usr_root") // never enrolled
	if _, err := relay.Ask(ctx, "mulford-spare", job); !errors.Is(err, fleet.ErrOffline) {
		t.Fatalf("a worker that never checked in was asked: %v", err)
	}
	f.Recognise(ctx, key, "dev")
	f.Recognise(ctx, otherKey, "dev")
	if _, err := relay.Ask(ctx, "impack-aws", job); !errors.Is(err, fleet.ErrNotServed) {
		t.Fatalf("a worker not serving Mulford was asked for Mulford's source: %v", err)
	}

	got := make(chan worker.Answer, 1)
	go func() {
		a, err := relay.Ask(ctx, "mulford-office", job)
		if err != nil {
			t.Error(err)
		}
		got <- a
	}()
	if jobs, _ := relay.Take(ctx, other, 300*time.Millisecond); len(jobs) != 0 {
		t.Fatalf("Impack's worker was handed Mulford's job: %+v", jobs)
	}
	jobs, err := relay.Take(ctx, w, 5*time.Second)
	if err != nil || len(jobs) != 1 || jobs[0].SQL != "SELECT 1" {
		t.Fatalf("took %+v %v", jobs, err)
	}
	if again, _ := relay.Take(ctx, w, 300*time.Millisecond); len(again) != 0 {
		t.Fatal("a job was handed out twice")
	}
	if err := relay.Finish(ctx, other, jobs[0].ID, worker.Answer{Error: "forged"}); err == nil {
		t.Fatal("another worker answered a job it was not handed")
	}
	answer := worker.Answer{Columns: []string{"n"}, Rows: [][]worker.Cell{{worker.CellOf(int64(1))}}}
	if err := relay.Finish(ctx, w, jobs[0].ID, answer); err != nil {
		t.Fatal(err)
	}
	select {
	case a := <-got:
		if a.Error != "" || len(a.Rows) != 1 {
			t.Fatalf("answer arrived as %+v", a)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the answer never reached the asker")
	}
}
