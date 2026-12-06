// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for control.go and printcontrol.go.

package run_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
A control chart is a line with its average and a band a few deviations either
side, and the points beyond the band marked: noise inside, a signal outside.
*/

func drawControl(t *testing.T, values []float64, extra string) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`CREATE TABLE waits (week TEXT, hours REAL)`); err != nil {
		t.Fatal(err)
	}
	for i, v := range values {
		if _, err := db.Exec(`INSERT INTO waits VALUES (?, ?)`, "w"+string(rune('a'+i)), v); err != nil {
			t.Fatal(err)
		}
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: waits}
spec:
  sources: [{ref: warehouse}]
  query: SELECT week, hours FROM waits
  fields:
    - {name: week,  type: string,  role: dimension}
    - {name: hours, type: decimal, role: measure, aggregate: sum, format: number, decimals: 1}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: waits}
spec:
  dataset: waits
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: control
          title: Hours to resolve
          x: {field: week}
          y: {field: hours}
` + extra))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"waits": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

// A steady ten weeks and one bad one: 122 hours over ten weeks, an average of
// 12.2 and a deviation of about 6, so two deviations up is about 24.2.
var oneBadWeek = []float64{10, 11, 9, 10, 12, 10, 11, 9, 10, 30}

func TestAControlChartMarksThePointsBeyondItsLimits(t *testing.T) {
	b := drawControl(t, oneBadWeek, "          sigma: 2\n")
	l := b.Limits
	if l == nil {
		t.Fatal("no limits")
	}
	sd := math.Sqrt(35.96)
	if math.Abs(l.Mean-12.2) > 1e-9 || math.Abs(l.Upper-(12.2+2*sd)) > 1e-9 || l.Lower == nil ||
		math.Abs(*l.Lower-(12.2-2*sd)) > 1e-9 {
		t.Errorf("limits %+v", l)
	}
	if !slices.Equal(b.Outside, []int{9}) {
		t.Errorf("outside %v, want the last week alone", b.Outside)
	}
	var names []string
	for _, r := range b.References {
		names = append(names, r.Label+" "+r.Formatted)
	}
	want := []string{"Upper limit (2σ) 24.2", "Average 12.2", "Lower limit (2σ) 0.2"}
	if !slices.Equal(names, want) {
		t.Errorf("lines %q, want %q", names, want)
	}
	if b.YAxis == nil || b.YAxis.Min > *l.Lower || b.YAxis.Max < 30 {
		t.Errorf("the scale does not reach the band and the points: %+v", b.YAxis)
	}
}

func TestAControlChartDropsALowerLimitNothingCanCross(t *testing.T) {
	// An average of 3 and a deviation of 2: three down is -3, which a count
	// of hours never reaches.
	b := drawControl(t, []float64{1, 5, 1, 5, 1, 5}, "")
	if b.Limits == nil || b.Limits.Lower != nil || b.Limits.Sigma != 3 {
		t.Fatalf("limits %+v", b.Limits)
	}
	if len(b.References) != 2 || b.References[0].Label != "Upper limit" {
		t.Errorf("lines %+v", b.References)
	}
	if b.YAxis.Min != 0 {
		t.Errorf("the scale starts at %g, want nothing", b.YAxis.Min)
	}
	out, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	// Nothing outside is a finding, sent as one.
	if !strings.Contains(string(out), `"outside":[]`) || !strings.Contains(string(out), `"limits":{`) {
		t.Errorf("json %s", out)
	}
}

func TestAControlChartPrintsItsBandAndItsSignals(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawControl(t, oneBadWeek, "          sigma: 2\n")}})[0]
	if len(c.Marks) == 0 || c.Marks[0].Kind != document.RectMark || c.Marks[0].Tone != "neutral-wash" {
		t.Fatalf("the band is not under everything: %+v", c.Marks[:1])
	}
	var red []document.Mark
	for _, d := range marksOf(c, document.DotMark) {
		if d.Tone == "down" {
			red = append(red, d)
		}
	}
	if len(red) != 1 || red[0].X < 0.9 {
		t.Errorf("signals %+v, want the last week's", red)
	}
	got := words(c)
	for _, w := range []string{"Upper limit (2σ) 24.2", "Average 12.2"} {
		if !strings.Contains(got, w) {
			t.Errorf("%q is not printed: %s", w, got)
		}
	}
}
