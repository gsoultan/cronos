// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for comparison.go and yearago.go.

package run_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
Two shops' takings. Shop a: 100 in October 2025, 150 in September 2026 and
200 in October 2026. Shop b took 9,000 in October 2025, which no reader
scoped to shop a may ever have compared against.
*/
const takingsSchema = `
CREATE TABLE takings (shop TEXT, day TEXT, amount REAL);
INSERT INTO takings VALUES
  ('a','2025-10-06', 100), ('a','2026-09-10', 150), ('a','2026-10-05', 200),
  ('b','2025-10-06', 9000);`

const takingsDataset = `
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: takings}
spec:
  sources: [{ref: warehouse}]
  query: SELECT shop, day, amount FROM takings
  fields:
    - {name: shop,   type: string,  role: dimension}
    - {name: day,    type: date,    role: dimension}
    - {name: amount, type: decimal, role: measure, aggregate: sum}
  rowLevelSecurity:
    - predicate: shop = {{ .scope.customer_id }}`

const takingsReport = `
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: takings}
spec:
  dataset: takings
  filters:
    - {name: period, type: date, bind: {takings: day}}
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: stat
          label: Takings
          value: {field: amount, aggregate: sum}
          trend: {field: day, grain: month}`

var takingsDBs int

func takings(t *testing.T) (*run.Service, run.Request) {
	t.Helper()
	takingsDBs++
	db, err := sql.Open("sqlite", fmt.Sprintf("file:takings%d?mode=memory&cache=shared", takingsDBs))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(takingsSchema); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(takingsDataset))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	return run.New(datasets{"takings": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db),
		Builder:  query.NewBuilder(query.SQLite{}),
	}}), run.Request{}
}

func takingsDelta(t *testing.T, req run.Request) *run.Delta {
	t.Helper()
	s, _ := takings(t)
	rep, err := yamlcodec.Loader{}.Report([]byte(takingsReport))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	v, err := s.Render(context.Background(), rep, req, customer("a"))
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0].Delta
}

// By default the last month is compared with the one before.
func TestAStatComparesWithThePeriodBefore(t *testing.T) {
	d := takingsDelta(t, run.Request{})
	if d == nil || d.Value != "+33.3%" || d.Label != "vs Sep 2026" {
		t.Fatalf("delta %+v, want +33.3%% vs Sep 2026", d)
	}
}

// Asked for last year, October is compared with the October before, and
// only with the October their row scope lets them read.
func TestAStatComparesWithTheSamePeriodLastYear(t *testing.T) {
	d := takingsDelta(t, run.Request{Compare: run.CompareYear})
	if d == nil || d.Value != "+100.0%" || d.Label != "vs Oct 2025" || !d.Good {
		t.Fatalf("delta %+v, want +100.0%% vs Oct 2025 — shop b's 9,000 must not be in it", d)
	}
}

// A period the reader picked is compared whole: the figure over it against
// the figure over the period before it, as long — or the same period a year
// before — never its last day against the day before.
func TestAFilteredPeriodIsComparedWhole(t *testing.T) {
	between := func(from, to string) map[string]query.FilterValue {
		return map[string]query.FilterValue{"period": {Op: query.Between, Values: []any{from, to}}}
	}
	for _, c := range []struct {
		req         run.Request
		value, want string
	}{
		// October, 200, against September, 150.
		{run.Request{Filters: between("2026-10-01", "2026-10-31")}, "+33.3%", "vs Sep 2026"},
		// The two months to October, 350, against the two before, nothing.
		{run.Request{Filters: between("2026-09-01", "2026-10-31")}, "", "Nothing in Jul – Aug 2026 to compare with"},
		// 2026, 350, against 2025, 100 — shop b's 9,000 not in it.
		{run.Request{Compare: run.CompareYear, Filters: between("2026-01-01", "2026-12-31")}, "+250.0%", "vs 2025"},
		// Ten days, 200 on the 5th, against the ten before, nothing.
		{run.Request{Filters: between("2026-10-01", "2026-10-10")}, "", "Nothing in 21 – 30 Sep 2026 to compare with"},
	} {
		d := takingsDelta(t, c.req)
		want := "vs"
		if c.value == "" {
			want = "none"
		}
		if d == nil || d.Value != c.value || d.Label != c.want || (want == "none") != (d.Dir == "none") {
			t.Errorf("filters %v compare %q: delta %+v, want %q %q", c.req.Filters, c.req.Compare, d, c.value, c.want)
		}
	}
}

// Nothing a year before is said as nothing to compare with, not as a change
// against the period before labelled as last year.
func TestNoYearBeforeIsSaidSo(t *testing.T) {
	d := takingsDelta(t, run.Request{Compare: run.CompareYear, Filters: map[string]query.FilterValue{
		"period": {Op: query.Between, Values: []any{"2026-09-01", "2026-09-30"}}}})
	if d == nil || d.Dir != "none" || d.Value != "" || d.Label != "Nothing in Sep 2025 to compare with" {
		t.Fatalf("delta %+v, want nothing to compare with", d)
	}
	s, _ := takings(t)
	rep, _ := yamlcodec.Loader{}.Report([]byte(takingsReport))
	v, err := s.Render(context.Background(), rep, run.Request{Compare: run.CompareYear}, customer("c"))
	if err != nil {
		t.Fatal(err)
	}
	if v.Blocks[0].Delta != nil {
		t.Errorf("a shop with no rows compared with something: %+v", v.Blocks[0].Delta)
	}
}

func TestAnUnknownComparisonIsRefused(t *testing.T) {
	s, _ := takings(t)
	rep, _ := yamlcodec.Loader{}.Report([]byte(takingsReport))
	_, err := s.Render(context.Background(), rep, run.Request{Compare: "decade"}, customer("a"))
	if !errors.Is(err, query.ErrBadArgument) {
		t.Fatalf("err %v, want a bad argument", err)
	}
}
