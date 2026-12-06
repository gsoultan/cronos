// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that performance reading is wired only where it can work.

package boot

import (
	"testing"

	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	appwl "github.com/gsoultan/cronos/internal/app/workload"
)

func TestNoStoreMeansNoPerformanceReader(t *testing.T) {
	if r := workloadReader(nil); r != nil {
		t.Fatalf("a nil store gave a reader %#v, which the server would mount", r)
	}
}

func TestOnlyExecutorsOverAReadableDatabaseReadPlans(t *testing.T) {
	ex := sqldriver.NewExecutor(nil)
	if _, ok := planReading(ex, "postgres").(appwl.Inspector); !ok {
		t.Fatal("a Postgres executor should read plans")
	}
	if _, ok := planReading(ex, "duckdb").(appwl.Inspector); ok {
		t.Fatal("a federated executor has no plan reader")
	}
	if r := advising(adviser(nil, nil, nil)); r != nil {
		t.Fatalf("a nil store gave an adviser %#v", r)
	}
	if r := planReader(nil); r != nil {
		t.Fatalf("a nil store gave a plan reader %#v", r)
	}
}
