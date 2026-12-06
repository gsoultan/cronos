// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for chartpick.go.

package run_test

import (
	"encoding/json"
	"strings"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/query"
)

// A report whose filters a click on its charts can set: a status by its text,
// a period by its month.
const pickedReport = `
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: picked}
spec:
  dataset: invoices
  filters:
    - {name: period, type: date, bind: {invoices: issued_at}}
    - {name: status, type: enum, values: [sent, overdue, paid], bind: {invoices: status}}
  outputs:
    - name: interactive
      renderer: interactive
      layout: &layout
        - {kind: stat, label: Billed, value: {field: total, aggregate: sum}}
        - kind: chart
          chart: column
          title: By month and status
          x: {field: issued_at, grain: month}
          series: {field: status}
          y: {field: total, aggregate: sum}
        - kind: chart
          chart: bar
          title: By customer
          x: {field: customer_name}
          y: {field: total, aggregate: sum}
        - kind: chart
          chart: line
          title: By day
          x: {field: issued_at, grain: day}
          y: {field: total, aggregate: sum}
    - name: pdf
      renderer: paginated
      layout: *layout
`

func pickedSetup(t *testing.T) (*run.Service, definition.Report) {
	t.Helper()
	s, _ := setup(t)
	rep, err := yamlcodec.Loader{}.Report([]byte(pickedReport))
	if err != nil {
		t.Fatal(err)
	}
	return s, rep
}

func picksOn(b run.Block) map[string]run.ChartPick {
	out := map[string]run.ChartPick{}
	for _, p := range b.Picks {
		out[p.On] = p
	}
	return out
}

// A chart says which filters a click on it sets, and on which of its
// dimensions; one with no filter bound to what it groups by offers none, and
// nor does a day bucket, whose labels do not say the year.
func TestAChartSaysWhichFiltersAClickSets(t *testing.T) {
	s, rep := pickedSetup(t)
	v := render(t, s, rep, run.Request{}, customer("c-1"))

	col := picksOn(v.Blocks[1])
	if p := col["x"]; p.Filter != "period" || p.Grain != "month" {
		t.Errorf("x pick = %+v, want period by month", p)
	}
	if p := col["series"]; p.Filter != "status" || p.Grain != "" {
		t.Errorf("series pick = %+v, want status", p)
	}
	if len(v.Blocks[2].Picks) != 0 {
		t.Errorf("no filter binds customer_name, got %+v", v.Blocks[2].Picks)
	}
	if len(v.Blocks[3].Picks) != 0 {
		t.Errorf("a day bucket's label has no year to pick by, got %+v", v.Blocks[3].Picks)
	}
}

/*
A chart a click sets a filter from is that filter's control, as a map is: it
keeps every bar the filter can be set to, the picked one marked, while the rest
of the report is narrowed — and on paper, where nothing can be clicked, it is
narrowed like everything else.
*/
func TestAChartThatPicksKeepsEveryBarItCanPick(t *testing.T) {
	s, rep := pickedSetup(t)
	sent := map[string]query.FilterValue{"status": {Op: query.In, Values: []any{"sent"}}}
	v := render(t, s, rep, run.Request{Filters: sent}, customer("c-1"))

	if got := len(v.Blocks[1].Groups); got != 3 {
		t.Errorf("the chart that picks drew %d statuses, want all three", got)
	}
	if p := picksOn(v.Blocks[1])["series"]; len(p.Values) != 1 || p.Values[0] != "sent" {
		t.Errorf("series pick holds %v, want sent", p.Values)
	}
	if v.Blocks[0].Value != "1,000" {
		t.Errorf("the stat beside it = %s, want 1,000 — narrowed to sent", v.Blocks[0].Value)
	}
	paper := render(t, s, rep, run.Request{Output: "pdf", Filters: sent}, customer("c-1"))
	if got := len(paper.Blocks[1].Groups); got != 1 {
		t.Errorf("on paper the chart drew %d statuses, want sent alone", got)
	}
	if len(paper.Blocks[1].Picks) != 0 {
		t.Error("a page cannot be clicked, so it offers nothing to pick")
	}
}

// A date filter holding exactly one of the chart's months is a click on it;
// any other range is the reader asking for less, and the chart is narrowed.
func TestAMonthPickedKeepsTheChartWholeAndARangeDoesNot(t *testing.T) {
	s, rep := pickedSetup(t)
	july := map[string]query.FilterValue{"period": {Op: query.Between, Values: []any{"2026-07-01", "2026-07-31"}}}
	v := render(t, s, rep, run.Request{Filters: july}, customer("c-1"))

	if got := len(v.Blocks[1].Groups[0].Bars); got != 2 {
		t.Errorf("picked July, the chart drew %d months, want both", got)
	}
	if p := picksOn(v.Blocks[1])["x"]; len(p.Values) != 2 || p.Values[0] != "2026-07-01" {
		t.Errorf("x pick holds %v", p.Values)
	}
	if v.Blocks[0].Value != "3,500" {
		t.Errorf("stat = %s, want July's 3,500", v.Blocks[0].Value)
	}

	jul := map[string]query.FilterValue{"period": {Op: query.Between, Values: []any{"2026-07-05", "2026-08-31"}}}
	x := render(t, s, rep, run.Request{Filters: jul}, customer("c-1"))
	if got := len(x.Blocks[1].Groups[0].Bars); got != 2 {
		t.Fatalf("drew %d months", got)
	}
	// 4 Jul falls outside: c-1's July is down to the 19th's 2,500.
	var july2 float64
	for _, g := range x.Blocks[1].Groups {
		july2 += g.Bars[0].Value
	}
	if july2 != 2500 {
		t.Errorf("a range that is not a month did not narrow the chart: July = %v", july2)
	}
}

// The picks reach the wire. A block writes its own JSON, key by key, so a
// field the struct carries is not one a browser sees until it is written
// there too — which is how the first build of this drew charts nobody could
// click.
func TestAChartsPicksAreInItsJSON(t *testing.T) {
	s, rep := pickedSetup(t)
	v := render(t, s, rep, run.Request{}, customer("c-1"))
	raw, err := json.Marshal(v.Blocks[1])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"picks":[{"filter":"period","on":"x","grain":"month"}`) {
		t.Errorf("picks missing from %s", raw)
	}
	stat, _ := json.Marshal(v.Blocks[0])
	if strings.Contains(string(stat), "picks") {
		t.Errorf("a stat has nothing to pick: %s", stat)
	}
}
