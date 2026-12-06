// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for variance.go and printvariance.go.

package run_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
A variance is each category's gap from its plan, as a bar from nothing: over
plan to the right, under it to the left, coloured by whether that is good.
*/

func drawVariance(t *testing.T, better string) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
CREATE TABLE lines (line TEXT, budget REAL, actual REAL);
INSERT INTO lines VALUES
  ('Revenue', 600, 650), ('Revenue', 400, 400),
  ('Payroll', -500, -550),
  ('Travel',  0, -20),
  ('Rent',    -100, -100);`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: lines}
spec:
  sources: [{ref: warehouse}]
  query: SELECT line, budget, actual FROM lines
  fields:
    - {name: line,   type: string,  role: dimension}
    - {name: budget, type: decimal, role: measure, aggregate: sum, label: Budget, format: currency, currency: USD}
    - {name: actual, type: decimal, role: measure, aggregate: sum, label: Actual, format: currency, currency: USD}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: pnl}
spec:
  dataset: lines
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: variance
          title: Against budget
          x: {field: line}
          ` + better + `
          metrics:
            - {field: budget}
            - {field: actual}
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"lines": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

func TestAVarianceIsEachRowsGapFromItsPlan(t *testing.T) {
	b := drawVariance(t, "")
	by := map[string]run.Variance{}
	for _, v := range b.Variances {
		by[v.Label] = v
	}
	if len(by) != 4 {
		t.Fatalf("rows %+v", b.Variances)
	}
	// In the order the buckets sort, which is the order a P&L is read in
	// when the report sorts it so: no reordering by size.
	if b.Variances[0].Label != "Payroll" || b.Variances[3].Label != "Travel" {
		t.Errorf("rows in the order %v", b.Variances)
	}
	rev, pay, travel, rent := by["Revenue"], by["Payroll"], by["Travel"], by["Rent"]
	if rev.Gap != 50 || !rev.Good || rev.GapSaid != "+$50" || rev.Share != "+5%" {
		t.Errorf("revenue is %+v", rev)
	}
	// A cost run 50 over a plan of 500 is 10% over, and worse, whatever the
	// signs the ledger keeps it in.
	if pay.Gap != -50 || pay.Good || pay.GapSaid != "−$50" || pay.Share != "−10%" {
		t.Errorf("payroll is %+v", pay)
	}
	if travel.Share != "" || !rent.Good || rent.GapSaid != "$0" {
		t.Errorf("travel %+v and rent %+v", travel, rent)
	}
	if len(b.Ends) != 2 || b.Ends[0] != "Budget" || b.Ends[1] != "Actual" {
		t.Errorf("the ends are %v", b.Ends)
	}
	if a := b.XAxis; a == nil || a.Min > -50 || a.Max < 50 {
		t.Errorf("the scale %+v does not reach every gap", a)
	}
}

func TestAVarianceWhereLowerIsBetterTurnsTheColours(t *testing.T) {
	b := drawVariance(t, "better: lower")
	for _, v := range b.Variances {
		if v.Label == "Revenue" && v.Good {
			t.Errorf("over plan where lower is better reads as good: %+v", v)
		}
	}
}

func TestAVariancePrintsABarARowFromNothing(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawVariance(t, "")}})[0]
	bars := marksOf(c, document.RectMark)
	if len(bars) != 4 {
		t.Fatalf("%d bars", len(bars))
	}
	tones := map[string]string{}
	for _, m := range bars {
		tones[m.Label] = m.Tone
	}
	if tones["Revenue"] != "up" || tones["Payroll"] != "down" {
		t.Errorf("tones %v", tones)
	}
	if !strings.Contains(words(c), "+$50 (+5%)") || len(c.Keys) != 2 || c.Keys[0].Label != "Better than Budget" {
		t.Errorf("words %q, keys %+v", words(c), c.Keys)
	}
}
