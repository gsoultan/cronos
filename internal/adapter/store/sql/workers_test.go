// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for workers.go, driven through fleet so the rule that spans workers is
// tested against the real store.

package sql_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/app/fleet"
	"github.com/gsoultan/cronos/internal/core/worker"
)

var (
	impack  = worker.Serve{Org: "impack", Project: "main", Host: "dashboard.impack-pratama.com"}
	mulford = worker.Serve{Org: "mulford", Project: "main", Host: "dashboard.mulford.id"}
)

func TestAWorkerEnrollsOnceAndIsKnownByItsKey(t *testing.T) {
	ctx := context.Background()
	f := fleet.New(open(t)).WithClock(func() time.Time { return StoreNow })

	w, token, err := f.Add(ctx, "impack-aws", []worker.Serve{impack, mulford}, "usr_root")
	if err != nil {
		t.Fatal(err)
	}
	got, key, err := f.Enroll(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != w.ID || !got.Enrolled || len(got.Serves) != 2 {
		t.Fatalf("enrolled as %+v", got)
	}
	if _, _, err := f.Enroll(ctx, token); !errors.Is(err, worker.ErrEnrollment) {
		t.Fatalf("a spent token enrolled again: %v — two machines would hold one worker's keys", err)
	}
	seen, err := f.Recognise(ctx, key, "1.4.0")
	if err != nil || seen.ID != w.ID || seen.Version != "1.4.0" {
		t.Fatalf("key not recognised: %+v %v", seen, err)
	}
	if _, err := f.Recognise(ctx, worker.NewKey(), ""); !errors.Is(err, worker.ErrKey) {
		t.Fatalf("a made-up key: %v", err)
	}
	if _, err := f.Recognise(ctx, token, ""); !errors.Is(err, worker.ErrKey) {
		t.Fatalf("the token used as a key: %v", err)
	}
}

func TestAnEnrollmentTokenExpires(t *testing.T) {
	ctx := context.Background()
	st := open(t)
	_, token, err := fleet.New(st).WithClock(func() time.Time { return StoreNow }).
		Add(ctx, "late", nil, "usr_root")
	if err != nil {
		t.Fatal(err)
	}
	later := fleet.New(st).WithClock(func() time.Time { return StoreNow.Add(fleet.EnrollFor + time.Minute) })
	if _, _, err := later.Enroll(ctx, token); !errors.Is(err, worker.ErrEnrollment) {
		t.Fatalf("an expired token enrolled: %v", err)
	}
}

func TestAnAddressAnswersForOneProjectAcrossWorkers(t *testing.T) {
	ctx := context.Background()
	f := fleet.New(open(t))
	if _, _, err := f.Add(ctx, "impack-onprem", []worker.Serve{impack}, "usr_root"); err != nil {
		t.Fatal(err)
	}
	// The same project at the same address on a second worker is how it stays
	// up when one is down.
	aws, _, err := f.Add(ctx, "impack-aws", []worker.Serve{impack, mulford}, "usr_root")
	if err != nil {
		t.Fatalf("a second worker for the same project's address: %v", err)
	}
	stolen := worker.Serve{Org: "mulford", Project: "main", Host: impack.Host}
	if _, _, err := f.Add(ctx, "evil", []worker.Serve{stolen}, "usr_root"); !errors.Is(err, worker.ErrHostTaken) {
		t.Fatalf("Impack's address given to Mulford: %v", err)
	}
	if _, err := f.Serve(ctx, aws.ID, []worker.Serve{stolen}); !errors.Is(err, worker.ErrHostTaken) {
		t.Fatalf("Impack's address given to Mulford by an edit: %v", err)
	}
	if _, _, err := f.Add(ctx, "impack-aws", nil, "usr_root"); !errors.Is(err, worker.ErrExists) {
		t.Fatalf("a second worker under one name: %v", err)
	}
}

func TestARemovedWorkersKeyOpensNothing(t *testing.T) {
	ctx := context.Background()
	f := fleet.New(open(t))
	w, token, _ := f.Add(ctx, "gone", []worker.Serve{mulford}, "usr_root")
	_, key, err := f.Enroll(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Remove(ctx, w.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Recognise(ctx, key, ""); !errors.Is(err, worker.ErrKey) {
		t.Fatalf("a removed worker's key: %v", err)
	}
	if _, err := f.Serve(ctx, w.ID, nil); !errors.Is(err, worker.ErrNotFound) {
		t.Fatalf("editing a removed worker: %v", err)
	}
}
