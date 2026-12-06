// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a timed executor measures each query once, labelled, without changing it.

package workload_test

import (
	"context"
	"errors"
	"testing"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/workload"
)

func TestATimedQueryIsRecordedOnceWhenItsRowsAreClosed(t *testing.T) {
	s := &sink{}
	exec := appwl.Wrap(fakeExec{rows: 42}, s, here, "warehouse-pg", "postgres")
	ctx := workload.WithOrigin(workload.WithBlock(workload.WithReport(
		context.Background(), "sales"), "Revenue by region"), workload.Portal)

	rows, err := exec.Execute(ctx, plan())
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
	}
	if len(s.in) != 0 {
		t.Fatal("recorded before the rows were closed")
	}
	rows.Close()
	rows.Close()
	if len(s.in) != 1 {
		t.Fatalf("recorded %d samples, want exactly 1", len(s.in))
	}
	got := s.in[0]
	if got.Rows != 42 || got.Org != "acme" || got.Project != "finance" || got.Source != "warehouse-pg" {
		t.Fatalf("sample: %+v", got)
	}
	if got.Labels.Report != "sales" || got.Labels.Block != "Revenue by region" || got.Labels.Origin != workload.Portal {
		t.Fatalf("labels: %+v", got.Labels)
	}
	if got.Statement == "" || containsValue(got.Statement, "EMEA") {
		t.Fatalf("statement kept a value or none at all: %q", got.Statement)
	}
}

func TestAFailedQueryIsRecordedAndItsErrorReturnedUnchanged(t *testing.T) {
	s := &sink{}
	boom := errors.New("pq: canceling statement due to statement timeout")
	_, err := appwl.Wrap(fakeExec{err: boom}, s, here, "pg", "postgres").Execute(context.Background(), plan())
	if !errors.Is(err, boom) {
		t.Fatalf("error changed: %v", err)
	}
	if len(s.in) != 1 || !s.in[0].Failed || !s.in[0].TimedOut {
		t.Fatalf("sample: %+v", s.in)
	}
}

func TestARowCapIsRecordedAsCappedNotFailed(t *testing.T) {
	s := &sink{}
	exec := appwl.Wrap(fakeExec{rows: 3, rerr: errors.New("sql: too many rows: more than 2 rows")},
		s, here, "pg", "postgres")
	rows, _ := exec.Execute(context.Background(), plan())
	for rows.Next() {
	}
	rows.Close()
	if !s.in[0].Capped || s.in[0].Failed {
		t.Fatalf("sample: %+v", s.in[0])
	}
}

func TestWrappingKeepsAnExecutorAbleToVerify(t *testing.T) {
	type verifier interface {
		Verify(context.Context, queryPlan) error
	}
	wrapped := appwl.Wrap(verifyingExec{}, &sink{}, here, "pg", "postgres")
	v, ok := wrapped.(verifier)
	if !ok {
		t.Fatal("a verifying executor lost Verify when timed — publishing would stop checking queries")
	}
	if err := v.Verify(context.Background(), plan()); err == nil || err.Error() != "verified" {
		t.Fatalf("Verify not delegated: %v", err)
	}
	if _, ok := appwl.Wrap(fakeExec{}, &sink{}, here, "pg", "postgres").(verifier); ok {
		t.Fatal("an executor that could not verify claims it can")
	}
}

func containsValue(s, v string) bool {
	for i := 0; i+len(v) <= len(s); i++ {
		if s[i:i+len(v)] == v {
			return true
		}
	}
	return false
}
