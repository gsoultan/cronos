// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for countries.go: a map shaded from a column of country names.

package run_test

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/query"
)

// The ways a sales table writes a country: a name, ISO codes of both widths,
// a short form, accents dropped, and one typo.
const salesSchema = `
CREATE TABLE sales (country TEXT, revenue REAL);
INSERT INTO sales VALUES
  ('France', 100), ('france', 20), ('DE', 50), ('USA', 300), ('IDN', 40),
  ('Cote d''Ivoire', 5), ('Untied States', 7), ('Singapore', 9);`

const salesDataset = `
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: sales}
spec:
  sources: [{ref: warehouse}]
  query: SELECT country, revenue FROM sales
  fields:
    - {name: country, type: string, role: dimension, label: Country}
    - {name: revenue, type: decimal, role: measure, aggregate: sum, label: Revenue}`

func countryMap(t *testing.T) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", fmt.Sprintf("file:countries%d?mode=memory&cache=shared", charts.Add(1)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(salesSchema); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(salesDataset))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: by-country}
spec:
  dataset: sales
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: map
          title: Revenue by country
          x: {field: country}
          y: {field: revenue, aggregate: sum}
          map: {countries: country}`))
	if err != nil {
		t.Fatal(err)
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

// A column of names and codes shades the countries they name, with no
// geometry in the dataset — and a name that is no country is said under the
// map, not dropped quietly.
func TestAMapShadesCountriesFromTheirNamesAndCodes(t *testing.T) {
	b := countryMap(t)
	got := map[string]float64{}
	for _, s := range b.Map.Shapes {
		if !strings.HasPrefix(s.Path, "M") || !strings.Contains(s.Path, "Z") {
			t.Errorf("%s is not a filled outline: %.40q", s.Label, s.Path)
		}
		got[s.Label] += s.Value
	}
	// France twice, in two spellings, is one country; a code is drawn under
	// the country's name.
	for label, want := range map[string]float64{
		"France": 120, "Germany": 50, "United States of America": 300, "Indonesia": 40,
		"Côte d'Ivoire": 5, "Singapore": 9,
	} {
		if got[label] != want {
			t.Errorf("%s = %v, want %v (shapes: %v)", label, got[label], want, got)
		}
	}
	if len(b.Map.Shapes) != 6 {
		t.Errorf("want six countries, got %d: %v", len(b.Map.Shapes), got)
	}
	if _, drawn := got["Untied States"]; drawn {
		t.Error("a typo was drawn as a country")
	}
	// The countries in view it does not shade are drawn plain beneath, so
	// France is read beside Spain rather than floating on paper — and none
	// of them is one it shades.
	if len(b.Map.Land) < 50 {
		t.Errorf("want the rest of the world beneath, got %d outlines", len(b.Map.Land))
	}
	shaded := map[string]bool{}
	for _, s := range b.Map.Shapes {
		shaded[s.Path] = true
	}
	for _, l := range b.Map.Land {
		if shaded[l] {
			t.Error("a shaded country is drawn again as plain land")
		}
	}
	if !strings.Contains(b.Map.Partial, `"Untied States"`) {
		t.Errorf("the unknown country is not named under the map: %q", b.Map.Partial)
	}
}
