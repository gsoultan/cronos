// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a fix runs only where it was allowed, by whom it may be, and is
// measured from the runs after it.

package workload_test

import (
	"context"
	"errors"
	"testing"
	"time"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

type fakeChanger struct {
	allow map[string]bool
	ran   []string
	fail  error
}

func (f *fakeChanger) MayChange(org, project, source string) bool { return f.allow[project] }
func (f *fakeChanger) Change(_ context.Context, org, project, source, stmt string) error {
	f.ran = append(f.ran, project+": "+stmt)
	return f.fail
}

type fakeRecorder struct{ again []string }

func (f *fakeRecorder) Flush(context.Context) error { return nil }
func (f *fakeRecorder) Again(org, project, source, fp string) {
	f.again = append(f.again, project+"/"+source)
}

var (
	owner   = principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner, Subject: "olivia"}
	finance = principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin, Subject: "fin"}
)

func applying(allow ...string) (*appwl.Service, *memStore, *fakeChanger, *fakeRecorder) {
	m := slowScans()
	ch := &fakeChanger{allow: map[string]bool{}}
	for _, p := range allow {
		ch.allow[p] = true
	}
	rec := &fakeRecorder{}
	svc := appwl.NewService(m).Locating(oneDatabase{}).Changing(ch, rec)
	appwl.RunInPlace(svc)
	return svc, m, ch, rec
}

func TestCronosRunsAFixOnlyWhereASourceAllowsIt(t *testing.T) {
	ctx := context.Background()
	svc, _, ch, _ := applying()
	recs, _ := svc.Recommendations(ctx, owner, 7, "")
	if len(recs) != 1 || recs[0].Runnable {
		t.Fatalf("no source allows changes, so nothing is runnable: %+v", recs)
	}
	if _, err := svc.Apply(ctx, owner, recs[0].ID, advice.ByCronos); !errors.Is(err, appwl.ErrNotRunnable) {
		t.Fatalf("ran without permission: %v %v", err, ch.ran)
	}

	svc, m, ch, rec := applying("sales")
	recs, _ = svc.Recommendations(ctx, owner, 7, "")
	if !recs[0].Runnable {
		t.Fatal("sales allows changes, so the shared fix is runnable")
	}
	if _, err := svc.Apply(ctx, finance, recs[0].ID, advice.ByCronos); !errors.Is(err, appwl.ErrNotAllowed) {
		t.Fatalf("a project admin had Cronos change a shared database: %v", err)
	}
	a, err := svc.Apply(ctx, owner, recs[0].ID, advice.ByCronos)
	if err != nil || len(ch.ran) != 1 || ch.ran[0][:7] != "sales: " || a.By != "olivia" {
		t.Fatalf("want it run once on sales' source: %v %v %+v", err, ch.ran, a)
	}
	if m.applied[0].Status != advice.Done || len(rec.again) != 2 {
		t.Fatalf("want it recorded done, and both projects' plans read again: %+v %v", m.applied, rec.again)
	}
	if left, _ := svc.Recommendations(ctx, owner, 7, ""); len(left) != 0 {
		t.Fatalf("a fix just made is recommended again before a plan says whether it took: %+v", left)
	}
	m.plans[0].ReadAt = time.Now().Add(time.Minute)
	if back, _ := svc.Recommendations(ctx, owner, 7, ""); len(back) != 1 {
		t.Fatal("a plan read after the fix, still scanning, should bring it back")
	}
}

func TestAFailedFixSaysWhyAndStaysRecommended(t *testing.T) {
	ctx := context.Background()
	svc, m, ch, _ := applying("finance")
	ch.fail = errors.New("permission denied for table orders")
	recs, _ := svc.Recommendations(ctx, owner, 7, "")
	if _, err := svc.Apply(ctx, owner, recs[0].ID, advice.ByCronos); err != nil {
		t.Fatal(err)
	}
	if m.applied[0].Status != advice.Failed || m.applied[0].Error == "" {
		t.Fatalf("%+v", m.applied[0])
	}
	if again, _ := svc.Recommendations(ctx, owner, 7, ""); len(again) != 1 {
		t.Fatal("a failed fix hid its recommendation")
	}
}

func TestAProjectAdminRecordsTheirOwnFixAndSeesTheirPart(t *testing.T) {
	ctx := context.Background()
	svc, m, ch, rec := applying()
	recs, _ := svc.Recommendations(ctx, finance, 7, "")
	if _, err := svc.Apply(ctx, finance, recs[0].ID, advice.ByHand); err != nil {
		t.Fatal(err)
	}
	if len(ch.ran) != 0 || len(m.applied[0].Projects) != 1 || len(rec.again) != 1 {
		t.Fatalf("by hand runs nothing and records finance's part: %v %+v", ch.ran, m.applied)
	}
	hour := time.Now().UTC().Truncate(time.Hour)
	fast := workload.Rollup{Key: workload.Key{Org: "acme", Project: "finance", Source: "pg",
		Fingerprint: m.statements[0].Fingerprint, Hour: hour.Add(time.Hour)}, Runs: 10, TotalMS: 200, MaxMS: 30}
	fast.Buckets[workload.Bucket(20*time.Millisecond)] = 10
	m.rollups = append(m.rollups, fast)
	list, err := svc.Applied(ctx, finance, "")
	if err != nil || len(list) != 1 || list[0].After == nil || list[0].After.Runs != 10 || list[0].Baseline != nil {
		t.Fatalf("want finance's fix measured by the 10 runs after it: %v %+v", err, list)
	}
	if other, _ := svc.Applied(ctx, principal.Principal{OrgID: "acme", ProjectID: "sales",
		ProjectRole: principal.ProjectAdmin}, ""); len(other) != 0 {
		t.Fatalf("sales sees finance's fix: %+v", other)
	}
	if _, err := svc.Apply(ctx, finance, "nope", advice.ByHand); !errors.Is(err, appwl.ErrNoSuchFix) {
		t.Fatalf("%v", err)
	}
}
