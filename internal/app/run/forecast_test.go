// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for forecast.go and printforecast.go.

package run_test

import (
	"context"
	"database/sql"
	"math"
	"strings"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
A forecast runs a line's straight-line trend past its last period, with the
range each period ahead is likely to fall in.
*/

func drawForecast(t *testing.T, grain string, rows string) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`CREATE TABLE sales (day TEXT, amount REAL); INSERT INTO sales VALUES ` + rows); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: sales}
spec:
  sources: [{ref: warehouse}]
  query: SELECT day, amount FROM sales
  fields:
    - {name: day,    type: date,    role: dimension}
    - {name: amount, type: decimal, role: measure, aggregate: sum, format: currency, currency: USD}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: ahead}
spec:
  dataset: sales
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: line
          title: Sales and where they are heading
          x: {field: day, grain: ` + grain + `}
          y: {field: amount}
          forecast: 2
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"sales": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

// 10, 20, 31, 39 across four months: a trend of about ten a month, scattered
// a little about it.
const fourMonths = `('2026-10-03', 10), ('2026-11-12', 20), ('2026-12-01', 31), ('2027-01-20', 39)`

func TestAForecastRunsTheTrendOnPastTheLastPeriod(t *testing.T) {
	b := drawForecast(t, "month", fourMonths)
	f := b.Forecast
	if f == nil || len(f.Fit) != 4 || len(f.Ahead) != 2 {
		t.Fatalf("forecast %+v", f)
	}
	// Least squares through 10, 20, 31, 39: slope 9.8, through 10.3 at the start.
	if math.Abs(f.Fit[0].Value-10.3) > 1e-9 || math.Abs(f.Ahead[0].Value-(10.3+9.8*4)) > 1e-9 {
		t.Errorf("trend %+v, ahead %+v", f.Fit[0], f.Ahead[0])
	}
	if f.Ahead[0].Label != "Feb 2027" || f.Ahead[1].Label != "Mar 2027" {
		t.Errorf("periods ahead %q and %q, want past the year's end", f.Ahead[0].Label, f.Ahead[1].Label)
	}
	near, far := f.Ahead[0], f.Ahead[1]
	if near.Low >= near.Value || near.High <= near.Value || far.High-far.Low <= near.High-near.Low {
		t.Errorf("the range does not widen further out: %+v, %+v", near, far)
	}
	if !strings.HasPrefix(near.Formatted, "$") || !strings.HasPrefix(near.HighSaid, "$") {
		t.Errorf("the forecast is not in the measure's format: %+v", near)
	}
	if b.YAxis.Max < far.High {
		t.Errorf("the scale stops at %g, under the range's top %g", b.YAxis.Max, far.High)
	}
}

func TestAForecastNamesYearsAndCutsAtNothing(t *testing.T) {
	// Falling fast: the range ahead would dip below nothing, which sales do not.
	b := drawForecast(t, "year", `('2023-01-10', 90), ('2024-04-10', 50), ('2025-07-10', 30), ('2026-10-10', 5)`)
	f := b.Forecast
	if f == nil || f.Ahead[0].Label != "2027" || f.Ahead[1].Label != "2028" {
		t.Fatalf("forecast %+v", f)
	}
	for _, a := range f.Ahead {
		if a.Low < 0 || a.Value < 0 {
			t.Errorf("%s forecasts below nothing: %+v", a.Label, a)
		}
	}
}

func TestAForecastPrintsItsRangeTrendAndPeriods(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawForecast(t, "month", fourMonths)}})[0]
	if len(marksOf(c, document.PolyMark)) != 1 {
		t.Errorf("no range under the forecast")
	}
	var dashed int
	for _, l := range marksOf(c, document.LineMark) {
		if l.Dash && len(l.Points) == 6 {
			dashed++
		}
	}
	if dashed != 1 {
		t.Errorf("%d dashed trends through all six periods", dashed)
	}
	if len(c.XTicks) != 6 || c.XTicks[5].Label != "Mar 2027" {
		t.Errorf("ticks %+v", c.XTicks)
	}
}
