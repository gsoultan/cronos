// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for block.go.

package query

import (
	"errors"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/definition"
)

func dated() definition.Dataset {
	ds := invoices()
	ds.Fields = append(ds.Fields,
		definition.Field{Name: "issued_at", Type: "date", Role: definition.Dimension},
		definition.Field{Name: "status", Type: "string", Role: definition.Dimension})
	return ds
}

func block(t *testing.T, ds definition.Dataset, blk definition.Block, d Dialect) string {
	t.Helper()
	plan, _, err := NewBuilder(d).WithClock(jan1).
		BuildBlock(ds, blk, map[string]any{"from": "2026-07-01"}, Filters{}, embedded("c-9"))
	if err != nil {
		t.Fatalf("build block: %v", err)
	}
	return plan.SQL()
}

// Reading four million rows to add them up is the difference between a report
// that opens and one that times out.
func TestAStatFoldsInTheDatabase(t *testing.T) {
	sql := block(t, dated(), definition.Block{
		Kind: definition.StatBlock, Label: "Total billed",
		Value: definition.MeasureRef{Field: "total", Aggregate: "sum"},
	}, Postgres{})

	if !strings.HasPrefix(sql, "SELECT SUM(total) AS value") {
		t.Errorf("the fold is not pushed down:\n%s", sql)
	}
	// Postgres names a bare SUM() column "sum" and MySQL names it "SUM(total)".
	if !strings.Contains(sql, "AS value") {
		t.Errorf("the aggregate is unaliased, so its column name is dialect-specific:\n%s", sql)
	}
}

// Row scope is inside the subquery, so a block cannot aggregate over rows the
// caller was never allowed to read.
func TestABlockCannotAggregatePastRowScope(t *testing.T) {
	sql := block(t, dated(), definition.Block{
		Kind:  definition.StatBlock,
		Value: definition.MeasureRef{Field: "total", Aggregate: "sum"},
	}, Postgres{})

	scope := strings.Index(sql, "customer_id = $")
	agg := strings.Index(sql, "SUM(total)")
	if scope < 0 {
		t.Fatalf("row scope is missing entirely:\n%s", sql)
	}
	if agg > scope {
		t.Errorf("the aggregate should wrap the scoped rows, not precede them:\n%s", sql)
	}
}

func TestABlockFallsBackToTheFieldsAggregate(t *testing.T) {
	sql := block(t, dated(), definition.Block{
		Kind:  definition.StatBlock,
		Value: definition.MeasureRef{Field: "total"}, // no aggregate on the block
	}, Postgres{})

	if !strings.Contains(sql, "SUM(total)") {
		t.Errorf("the dataset field declares sum; the block should inherit it:\n%s", sql)
	}
}

func TestChartsBucketPerDialect(t *testing.T) {
	blk := definition.Block{
		Kind: definition.ChartBlock, Chart: "bar", Title: "Billed by month",
		X: definition.DimensionRef{Field: "issued_at", Grain: "month"},
		Y: definition.MeasureRef{Field: "total", Aggregate: "sum"},
	}

	pg := block(t, dated(), blk, Postgres{})
	if !strings.Contains(pg, "date_trunc('month', issued_at) AS bucket") {
		t.Errorf("postgres should truncate natively:\n%s", pg)
	}
	lite := block(t, dated(), blk, SQLite{})
	if !strings.Contains(lite, "strftime('%Y-%m-01', issued_at) AS bucket") {
		t.Errorf("sqlite has no date_trunc:\n%s", lite)
	}
	/*
	   Grouped by the expression, not by an ordinal.

	   This asserted `GROUP BY 1` and every dialect that existed accepted it.
	   SQL Server does not — it reads the 1 as a constant and answers "each
	   GROUP BY expression must contain at least one column that is not an outer
	   reference", which is a sentence nobody would connect to a chart. Found by
	   running a report against a real server.

	   The same string is interpolated into both places, so the drift the
	   ordinal was avoiding cannot happen.
	*/
	for name, sql := range map[string]string{"postgres": pg, "sqlite": lite} {
		bucket := sql[strings.Index(sql, "SELECT ")+len("SELECT ") : strings.Index(sql, " AS bucket")]
		if !strings.Contains(sql, "GROUP BY "+bucket) {
			t.Errorf("%s does not group by the bucket expression:\n%s", name, sql)
		}
		if strings.Contains(sql, "GROUP BY 1") {
			t.Errorf("%s groups by an ordinal, which sql server reads as a constant:\n%s", name, sql)
		}
	}

	// SQL Server, for the same block, and the arithmetic that works before 2022.
	ms := block(t, dated(), blk, SQLServer{})
	if !strings.Contains(ms, "DATEADD(month, DATEDIFF(month, 0, issued_at), 0) AS bucket") {
		t.Errorf("sqlserver should truncate with DATEADD:\n%s", ms)
	}
	if !strings.Contains(ms, "GROUP BY DATEADD(month, DATEDIFF(month, 0, issued_at), 0)") {
		t.Errorf("sqlserver does not group by the expression:\n%s", ms)
	}
	// Its arguments are named, so a `?` anywhere would be a literal question
	// mark reaching the server.
	if strings.Contains(ms, "?") {
		t.Errorf("sqlserver has a positional placeholder in it:\n%s", ms)
	}
}

// A chart bucketed by the wrong period is wrong in a way nobody reads as an
// error, so a dialect that cannot do it says so.
func TestAnUnsupportedGrainIsRefusedNotApproximated(t *testing.T) {
	blk := definition.Block{
		Kind: definition.ChartBlock, Chart: "bar",
		X: definition.DimensionRef{Field: "issued_at", Grain: "quarter"},
		Y: definition.MeasureRef{Field: "total", Aggregate: "sum"},
	}
	if _, _, err := NewBuilder(SQLite{}).WithClock(jan1).
		BuildBlock(dated(), blk, map[string]any{"from": "2026-07-01"}, Filters{}, embedded("c-9")); err == nil {
		t.Error("sqlite cannot bucket by quarter compatibly and should say so")
	}
	// The same block compiles where the dialect can express it.
	if sql := block(t, dated(), blk, Postgres{}); !strings.Contains(sql, "date_trunc('quarter'") {
		t.Errorf("postgres can:\n%s", sql)
	}
}

func TestATableIsOrderedAndCapped(t *testing.T) {
	sql := block(t, dated(), definition.Block{
		Kind:     definition.TableBlock,
		Columns:  []string{"customer_name", "issued_at", "total"},
		Sort:     []definition.SortKey{{Field: "issued_at", Dir: "desc"}, {Field: "total"}},
		PageSize: 50,
	}, Postgres{})

	if !strings.HasPrefix(sql, "SELECT customer_name, issued_at, total") {
		t.Errorf("columns in declared order:\n%s", sql)
	}
	if !strings.Contains(sql, "ORDER BY issued_at DESC, total ASC") {
		t.Errorf("a tiebreak keeps two runs in the same order:\n%s", sql)
	}
	if !strings.HasSuffix(sql, "LIMIT 50") {
		t.Errorf("the page size should cap it:\n%s", sql)
	}
}

// A block with no limit is how a report that worked on ten thousand rows falls
// over on ten million.
func TestATableIsCappedEvenWhenTheAuthorForgot(t *testing.T) {
	sql := block(t, dated(), definition.Block{
		Kind: definition.TableBlock, Columns: []string{"total"},
	}, Postgres{})

	if !strings.HasSuffix(sql, "LIMIT 100") {
		t.Errorf("want the default cap:\n%s", sql)
	}
}

func TestBlocksAreRefused(t *testing.T) {
	cases := []struct {
		name string
		blk  definition.Block
		says string
	}{
		// Field names are the only part of a block that becomes text.
		{"a field the dataset does not publish", definition.Block{
			Kind: definition.StatBlock, Value: definition.MeasureRef{Field: "profit", Aggregate: "sum"},
		}, `"profit" is not a field`},

		{"an aggregate nobody implements", definition.Block{
			Kind: definition.StatBlock, Value: definition.MeasureRef{Field: "total", Aggregate: "median"},
		}, "not an aggregate"},

		{"a measure nothing says how to fold", definition.Block{
			Kind: definition.StatBlock, Value: definition.MeasureRef{Field: "customer_name"},
		}, "says how to fold"},

		{"a sort column that does not exist", definition.Block{
			Kind: definition.TableBlock, Columns: []string{"total"},
			Sort: []definition.SortKey{{Field: "sneaky"}},
		}, `"sneaky" is not a field`},

		{"a sort direction that is neither", definition.Block{
			Kind: definition.TableBlock, Columns: []string{"total"},
			Sort: []definition.SortKey{{Field: "total", Dir: "sideways"}},
		}, "not asc or desc"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := NewBuilder(Postgres{}).WithClock(jan1).BuildBlock(
				dated(), c.blk, map[string]any{"from": "2026-07-01"}, Filters{}, embedded("c-9"))
			if !errors.Is(err, ErrBadTemplate) {
				t.Fatalf("got %v, want ErrBadTemplate", err)
			}
			if !strings.Contains(err.Error(), c.says) {
				t.Errorf("message %q does not say %q", err, c.says)
			}
		})
	}
}

func TestRowsAreCappedInEachDialectsOwnWords(t *testing.T) {
	// LIMIT is a trailing clause in three of these and does not exist in the
	// fourth. Writing it unconditionally compiled and passed every test here,
	// and answered "Incorrect syntax near 'LIMIT'" against a real SQL Server —
	// found by the live database checks, which is three minutes of CI later
	// than this.
	blk := definition.Block{
		Kind: definition.ChartBlock, Chart: "bar", Title: "Billed by month",
		X: definition.DimensionRef{Field: "issued_at", Grain: "month"},
		Y: definition.MeasureRef{Field: "total", Aggregate: "sum"},
	}
	table := definition.Block{
		Kind: definition.TableBlock, Title: "Invoices",
		Columns: []string{"issued_at", "total"}, PageSize: 25,
	}

	for _, c := range []struct {
		name    string
		dialect Dialect
		// want is the text the cap takes in this dialect; unwanted is the
		// spelling that is not in it.
		want, unwanted string
	}{
		{"postgres", Postgres{}, "LIMIT 5000", "TOP"},
		{"sqlite", SQLite{}, "LIMIT 5000", "TOP"},
		{"mysql", MySQL{}, "LIMIT 5000", "TOP"},
		{"sqlserver", SQLServer{}, "TOP (5000)", "LIMIT"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sql := block(t, dated(), blk, c.dialect)
			if !strings.Contains(sql, c.want) {
				t.Errorf("chart is not capped with %q:\n%s", c.want, sql)
			}
			if strings.Contains(sql, c.unwanted) {
				t.Errorf("chart uses %q, which is not in this dialect:\n%s", c.unwanted, sql)
			}

			// A table is capped by the same route, and had the same bug.
			rows := block(t, dated(), table, c.dialect)
			if strings.Contains(rows, c.unwanted) {
				t.Errorf("table uses %q, which is not in this dialect:\n%s", c.unwanted, rows)
			}
		})
	}
}

// A gauge folds the whole set and orders nothing, which is why SQL Server takes
// TOP here rather than the OFFSET/FETCH form — that one requires an ORDER BY.
func TestACappedStatementWithNoOrderingStillCompiles(t *testing.T) {
	target := 100.0
	blk := definition.Block{
		Kind: definition.ChartBlock, Chart: "gauge", Title: "Against plan",
		Y:      definition.MeasureRef{Field: "total", Aggregate: "sum"},
		Target: definition.Target{Value: &target},
	}
	sql := block(t, dated(), blk, SQLServer{})
	if !strings.Contains(sql, "TOP (5000)") {
		t.Errorf("a gauge is not capped:\n%s", sql)
	}
	if strings.Contains(sql, "ORDER BY") || strings.Contains(sql, "OFFSET") {
		t.Errorf("a gauge grew an ordering it does not need:\n%s", sql)
	}
}

// A bullet chart reads a value and its target per category, inside the rows
// the caller may read — and a fixed target never reaches the statement.
func TestABulletFoldsPerCategoryInsideRowScope(t *testing.T) {
	target := 1000.0
	sql := block(t, dated(), definition.Block{
		Kind: definition.ChartBlock, Chart: definition.BulletChart, Title: "Against plan",
		X:      definition.DimensionRef{Field: "status"},
		Y:      definition.MeasureRef{Field: "total", Aggregate: "sum"},
		Target: definition.Target{Value: &target},
	}, Postgres{})
	for _, want := range []string{"status AS bucket", "SUM(total) AS value", "GROUP BY status", "ORDER BY 1"} {
		if !strings.Contains(sql, want) {
			t.Errorf("a bullet's statement is missing %q:\n%s", want, sql)
		}
	}
	if scope, agg := strings.Index(sql, "customer_id = $"), strings.Index(sql, "SUM(total)"); scope < 0 || agg > scope {
		t.Errorf("a bullet does not fold inside row scope:\n%s", sql)
	}
	if strings.Contains(sql, "1000") || strings.Contains(sql, "AS target") {
		t.Errorf("a fixed target reached the statement:\n%s", sql)
	}
}

// A bullet whose target is a column reads it beside the value.
func TestABulletReadsItsTargetColumn(t *testing.T) {
	sql := block(t, dated(), definition.Block{
		Kind: definition.ChartBlock, Chart: definition.BulletChart, Title: "Against plan",
		X:      definition.DimensionRef{Field: "status"},
		Y:      definition.MeasureRef{Field: "total", Aggregate: "sum"},
		Target: definition.Target{Field: "total", Aggregate: "max"},
	}, Postgres{})
	if !strings.Contains(sql, "MAX(total) AS target") {
		t.Errorf("the target column is not read:\n%s", sql)
	}
}

// A box plot ranks rows inside row scope, in each dialect here: window
// functions and CASE, which all four have, and capped as every chart is.
func TestABoxPlotRanksInsideRowScope(t *testing.T) {
	blk := definition.Block{
		Kind: definition.ChartBlock, Chart: definition.BoxplotChart, Title: "Spread",
		X: definition.DimensionRef{Field: "status"},
		Y: definition.MeasureRef{Field: "total"},
	}
	for _, d := range []Dialect{Postgres{}, SQLite{}, MySQL{}, SQLServer{}} {
		sql := block(t, dated(), blk, d)
		for _, want := range []string{"ROW_NUMBER() OVER (PARTITION BY status ORDER BY total)",
			"COUNT(*) OVER (PARTITION BY status)", "GROUP BY q.bucket", "total IS NOT NULL"} {
			if !strings.Contains(sql, want) {
				t.Errorf("%T: a box plot's statement is missing %q:\n%s", d, want, sql)
			}
		}
		if scope, rank := strings.Index(sql, "customer_id = "), strings.Index(sql, "ROW_NUMBER()"); scope < 0 || rank > scope {
			t.Errorf("%T: a box plot does not rank inside row scope:\n%s", d, sql)
		}
	}
}

// A histogram's bins are cut inside row scope, from edges the server wrote,
// and its field has to be a number.
func TestAHistogramBinsInsideRowScope(t *testing.T) {
	blk := definition.Block{
		Kind: definition.ChartBlock, Chart: definition.HistogramChart, Title: "Sizes",
		X: definition.DimensionRef{Field: "total"},
	}
	plan, err := NewBuilder(Postgres{}).WithClock(jan1).BuildHistogram(dated(), blk,
		map[string]any{"from": "2026-07-01"}, Filters{}, embedded("c-9"), Bins{Origin: 0, Step: 500, Count: 4})
	if err != nil {
		t.Fatal(err)
	}
	sql := plan.SQL()
	for _, want := range []string{"FLOOR((total - 0E+00) / 5E+02)", "WHEN f.at > 3 THEN 3", "GROUP BY h.bin", "COUNT(*) AS value"} {
		if !strings.Contains(sql, want) {
			t.Errorf("a histogram's statement is missing %q:\n%s", want, sql)
		}
	}
	if scope, bin := strings.Index(sql, "customer_id = $"), strings.Index(sql, "FLOOR("); scope < 0 || bin > scope {
		t.Errorf("a histogram does not bin inside row scope:\n%s", sql)
	}
	if _, err := NewBuilder(Postgres{}).BuildHistogram(dated(), blk, nil, Filters{}, embedded("c-9"),
		Bins{Step: -1, Count: 4}); !errors.Is(err, ErrBadTemplate) {
		t.Errorf("bins of a negative width were compiled: %v", err)
	}
	blk.X.Field = "status"
	if _, _, err := NewBuilder(Postgres{}).BuildBlock(dated(), blk, map[string]any{"from": "2026-07-01"},
		Filters{}, embedded("c-9")); !errors.Is(err, ErrBadTemplate) {
		t.Errorf("a histogram of a string was compiled: %v", err)
	}
}

// A pivot reads its pairs folded in the database, ordered down the rows; the
// crossing is the reader's. An average brings the sum and count its totals are
// worked out from, because a total of averages is not their average.
func TestAPivotFoldsItsPairsInTheDatabase(t *testing.T) {
	blk := definition.Block{
		Kind: definition.PivotBlock, Value: definition.MeasureRef{Field: "total"},
		Pivot: &definition.Pivot{
			Rows:    definition.DimensionRef{Field: "status"},
			Columns: definition.DimensionRef{Field: "issued_at", Grain: "month"},
		},
	}
	sql := block(t, dated(), blk, Postgres{})
	for _, want := range []string{
		"SELECT status AS pivot_row, date_trunc('month', issued_at) AS pivot_column, SUM(total) AS value",
		"GROUP BY status, date_trunc('month', issued_at)", "ORDER BY 1, 2", "LIMIT 50001",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("missing %q:\n%s", want, sql)
		}
	}
	if strings.Contains(sql, "part_sum") {
		t.Errorf("a sum carries the parts of an average:\n%s", sql)
	}

	blk.Value.Aggregate = "avg"
	if sql := block(t, dated(), blk, Postgres{}); !strings.Contains(sql,
		"AVG(total) AS value, SUM(total) AS part_sum, COUNT(total) AS part_count") {
		t.Errorf("an average is missing its parts:\n%s", sql)
	}
}
