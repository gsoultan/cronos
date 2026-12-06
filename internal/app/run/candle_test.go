// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for candle.go and printcandle.go.

package run_test

import (
	"context"
	"database/sql"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/query"
)

func drawCandles(t *testing.T) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	// March's high is quoted under its close: the wick is widened to reach it.
	if _, err := db.Exec(`
CREATE TABLE quotes (day TEXT, open REAL, high REAL, low REAL, close REAL);
INSERT INTO quotes VALUES
  ('Jan', 100, 108, 97, 106),
  ('Feb', 106, 107, 95, 96),
  ('Mar', 96, 99, 94, 101);`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: quotes}
spec:
  sources: [{ref: warehouse}]
  query: SELECT day, open, high, low, close FROM quotes
  fields:
    - {name: day,   type: string,  role: dimension}
    - {name: open,  type: decimal, role: measure, aggregate: avg, format: currency, currency: USD}
    - {name: high,  type: decimal, role: measure, aggregate: max}
    - {name: low,   type: decimal, role: measure, aggregate: min}
    - {name: close, type: decimal, role: measure, aggregate: avg}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: prices}
spec:
  dataset: quotes
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: candlestick
          title: Prices
          x: {field: day}
          metrics:
            - {field: open}
            - {field: high}
            - {field: low}
            - {field: close}
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"quotes": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

func TestACandleIsEachPeriodsOpenHighLowAndClose(t *testing.T) {
	b := drawCandles(t)
	if len(b.Candles) != 3 {
		t.Fatalf("candles %+v", b.Candles)
	}
	by := map[string]run.Candle{}
	for _, k := range b.Candles {
		by[k.Label] = k
	}
	jan, feb, mar := by["Jan"], by["Feb"], by["Mar"]
	if jan.Open != 100 || jan.High != 108 || jan.Low != 97 || jan.Close != 106 || !jan.Up {
		t.Errorf("january is %+v", jan)
	}
	if feb.Up {
		t.Errorf("february closed lower and reads as up: %+v", feb)
	}
	// Formatted in the first metric's format, all four.
	if jan.Said != [4]string{"$100", "$108", "$97", "$106"} {
		t.Errorf("january says %v", jan.Said)
	}
	if mar.High != 101 || !mar.Up {
		t.Errorf("march's high was not widened to its close: %+v", mar)
	}
	// Over where the prices are, not from nothing.
	if a := b.YAxis; a == nil || a.Min > 94 || a.Max < 108 || a.Min < 50 {
		t.Errorf("the scale is %+v", a)
	}
}

func TestACandlePrintsAWickAndABodyAPeriod(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawCandles(t)}})[0]
	bodies, wicks := marksOf(c, document.RectMark), marksOf(c, document.LineMark)
	if len(bodies) != 3 || len(wicks) != 3 {
		t.Fatalf("%d bodies and %d wicks", len(bodies), len(wicks))
	}
	tones := map[string]string{}
	for _, m := range bodies {
		tones[m.Label] = m.Tone
	}
	if tones["Jan"] != "up" || tones["Feb"] != "down" {
		t.Errorf("tones %v", tones)
	}
	if len(c.Keys) != 2 || len(c.XTicks) != 3 {
		t.Errorf("keys %v, x ticks %v", c.Keys, c.XTicks)
	}
}
