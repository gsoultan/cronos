// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// read turns a result set into the block a viewer draws.

package run

import (
	"fmt"

	"github.com/gsoultan/cronos/internal/core/definition"
)

// read turns a result set into the block a viewer draws.
//
// Split by kind rather than one generic reader, because the three shapes want
// genuinely different things: a stat wants one cell, a chart wants two
// columns, a table wants all of them as text.
func read(blk definition.Block, ds definition.Dataset, rows Rows, cov *Coverage) (Block, error) {
	out := Block{Kind: string(blk.Kind), Title: blk.Heading(), Coverage: cov}

	var err error
	switch blk.Kind {
	case definition.StatBlock:
		var target *float64
		out.Value, out.figure, target, err = readStat(rows)
		if blk.Target.Fixed() {
			target = blk.Target.Value
		}
		out.Goal = goalOf(blk.Target, out.figure, target)
	case definition.ChartBlock:
		out.Chart = string(blk.Chart)
		err = readChart(&out, blk, ds, rows)
	case definition.TableBlock:
		out.Columns, out.Rows, err = readTable(blk, ds, rows)
		out.Total = len(out.Rows)
	case definition.PivotBlock:
		// Crossed here, and sent on as the table it now is.
		var x crosstab
		x, err = readPivot(blk, ds, rows)
		out.Kind = string(definition.TableBlock)
		out.Columns, out.Rows = x.table(blk, ds)
		// Its rows, not its lines: the totals line is not a row anybody's
		// data has, and past the cap the folded line stands for several.
		out.Total = len(x.rows)
	default:
		err = fmt.Errorf("%w: cannot read a %q block", ErrNotRenderable, blk.Kind)
	}
	if err != nil {
		return Block{}, err
	}
	return out, rows.Err()
}

// readChart reads whichever shape the chart's type asked the compiler for.
//
// Series stays an empty slice on the types that do not use it, rather than
// nil: it is the chart kind's collection, and a viewer reading `series.map`
// should not have to know which types filled it in.
func readChart(out *Block, blk definition.Block, ds definition.Dataset, rows Rows) error {
	out.Series = []Bar{}
	var err error
	switch {
	case blk.Chart.Geographic():
		out.Map, err = readMap(blk, ds, rows)
	case blk.Chart.Plots():
		var x, y Axis
		out.Points, x, y, err = readPoints(rows, blk.Series.Field != "", blk.Size.Field != "")
		out.XAxis, out.YAxis = &x, &y
		out.quadrantsOf(blk.Quadrants)
	case blk.Chart.Folded():
		out.Gauge, err = readGauge(blk, rows)
	case blk.Chart == definition.BulletChart:
		out.Bullets, out.XAxis, err = readBullets(blk, rows)
		out.Bands = bandsOf(blk)
	case blk.Chart == definition.BoxplotChart:
		var y Axis
		out.Boxes, y, err = readBoxes(blk, rows)
		out.YAxis = &y
	case blk.Chart.Quantiles():
		err = out.readQuantiles(blk, rows)
	case blk.Chart.Mixes():
		var y Axis
		out.Tracks, y, out.Axis2, err = readCombo(blk, rows)
		out.YAxis = &y
	case blk.Chart == definition.TimelineChart:
		out.Spans, out.XAxis, err = readTimeline(blk, rows)
	case blk.Chart == definition.DumbbellChart || blk.Chart == definition.ButterflyChart:
		out.Dumbbells, out.Ends, out.XAxis, err = readDumbbells(blk, rows)
	case blk.Chart == definition.BumpChart:
		if err = out.readSplit(blk, rows); err == nil {
			rank(out.Groups)
		}
	case blk.Chart == definition.SlopeChart:
		if err = out.readSplit(blk, rows); err == nil {
			out.slope()
		}
	case blk.Chart == definition.DivergingChart:
		out.Divergences, out.Levels, out.XAxis, err = readDiverging(blk, rows)
	case blk.Chart == definition.VarianceChart:
		out.Variances, out.Ends, out.XAxis, err = readVariances(blk, rows)
	case blk.Chart == definition.ParetoChart:
		out.Tracks, out.YAxis, out.Axis2, err = readPareto(blk, ds, rows)
	case blk.Chart == definition.FunnelChart:
		out.Stages, err = readFunnel(blk, rows)
	case blk.Chart == definition.WaterfallChart:
		var y Axis
		out.Steps, y, err = readWaterfall(blk, rows)
		out.YAxis = &y
	case blk.Chart == definition.CandlestickChart:
		var y Axis
		out.Candles, y, err = readCandles(blk, rows)
		out.YAxis = &y
	case blk.Chart == definition.TreeChart:
		out.Tree, err = readTree(blk, rows)
	case blk.Chart == definition.MarimekkoChart:
		out.Segments, err = readMekko(blk, rows)
	case blk.Chart == definition.CohortChart:
		err = out.readCohort(blk, rows)
	case blk.Chart.Gridded():
		err = out.readGrid(blk, rows)
	case blk.Chart == definition.TreemapChart:
		out.Rects, err = readTreemap(blk, rows)
	case blk.Chart == definition.SankeyChart:
		err = out.readSankey(blk, rows)
	case blk.Chart == definition.SunburstChart:
		err = out.readSunburst(blk, rows)
	case blk.Chart == definition.CalendarChart:
		out.Days, err = readDays(rows)
	case blk.Series.Field != "":
		err = out.readSplit(blk, rows)
	default:
		err = out.readShares(blk, rows)
	}
	if err == nil {
		out.scaleFor(blk.Chart)
	}
	if err == nil && blk.Chart == definition.ControlChart {
		out.control(blk.Spread())
	}
	out.Step, out.Smooth = blk.Step, blk.Smooth
	if err == nil && blk.Chart == definition.WaffleChart {
		out.waffle()
	}
	if err == nil && blk.Forecast > 0 {
		out.forecast(blk.Forecast, blk.X.Grain)
	}
	return err
}

// readSplit reads a chart split by series: a group per series, dense over the
// buckets, and each stack's total where the series stack.
func (out *Block) readSplit(blk definition.Block, rows Rows) error {
	var err error
	out.Stacked, out.Percent = blk.Stacked.On(), blk.Stacked.Shares()
	out.Facets = blk.Facet
	out.Groups, err = readGroups(rows, blk.X.Grain)
	if err == nil && out.Stacked {
		out.Totals = totals(out.Groups)
	}
	return err
}

// readSunburst reads a sunburst's parts as a grouped chart does, and the whole
// they make, formatted with them, for its middle.
func (out *Block) readSunburst(blk definition.Block, rows Rows) error {
	var err error
	out.Groups, err = readGroups(rows, blk.X.Grain)
	var parts []Bar
	for _, g := range out.Groups {
		parts = append(parts, g.Bars...)
	}
	out.Totals = []Bar{sumOf(parts)}
	return err
}

// readSankey reads a sankey's pairs as a grouped chart does, and lays it out.
func (out *Block) readSankey(blk definition.Block, rows Rows) error {
	pairs, err := readGroups(rows, blk.X.Grain)
	if err == nil {
		out.Sankey = layoutSankey(pairs)
	}
	return err
}

// readGrid reads a heatmap's cells and the labels down and across it.
func (out *Block) readGrid(blk definition.Block, rows Rows) error {
	g, err := readHeatmap(blk, rows)
	if err != nil {
		return err
	}
	out.Cells, out.HeatRows, out.HeatColumns = g.cells, g.rows, g.columns
	// Total is the grid the data asked for, which may exceed the one drawn —
	// the same promise a table's Total makes about its page.
	if g.full > len(g.cells) {
		out.Total = g.full
	}
	return nil
}

// readShares reads one series and, for a chart of parts of a whole, the whole.
func (out *Block) readShares(blk definition.Block, rows Rows) error {
	var err error
	out.Series, err = readSeries(rows, blk.X.Grain)
	if err == nil && blk.Chart.Divides() {
		out.Totals = []Bar{sumOf(out.Series)}
	}
	return err
}

// sumOf is the total of the parts a share chart draws — the ones above
// nothing, which are the only ones a slice can be — formatted here with the
// parts, so the middle of a donut says it in the same form they do.
func sumOf(parts []Bar) Bar {
	var sum float64
	for _, p := range parts {
		if p.Value > 0 {
			sum += p.Value
		}
	}
	return Bar{Label: "Total", Value: sum, Formatted: compact(sum)}
}

// scaleFor gives the chart types that draw against a measured axis one, with
// its ticks already formatted.
//
// A bar needs none: the number sits beside each bar, and a bar drawn against
// the largest value ranks while its label states. A line has no room for a
// label per point, so the axis is the only thing carrying the magnitude — and
// a viewer choosing its own ticks would be the one part of the report this
// engine did not format.
//
// A column chart and a radar are read against theirs as a line is, and both
// start at nothing: a column stands on it, and a radar's middle is it.
func (b *Block) scaleFor(chart definition.ChartType) {
	var y Axis
	switch chart {
	case definition.LineChart, definition.AreaChart, definition.ControlChart:
		y = axis(b.heights())
	case definition.ColumnChart, definition.RadarChart:
		if b.Percent {
			y = shareAxis(b.Groups)
		} else {
			y = axis(append(b.reaches(), 0))
		}
	default:
		return
	}
	b.YAxis = &y
}

// heights are what a line chart's scale has to reach: every point, or a
// stacked area's top edge.
func (b *Block) heights() []float64 {
	var values []float64
	switch {
	case b.Totals != nil:
		// A stacked area is read at its top edge, so the scale has to reach
		// the stack's height rather than its tallest single series.
		for _, t := range b.Totals {
			values = append(values, t.Value)
		}
	case b.Groups != nil:
		for _, g := range b.Groups {
			for _, bar := range g.Bars {
				values = append(values, bar.Value)
			}
		}
	default:
		for _, bar := range b.Series {
			values = append(values, bar.Value)
		}
	}
	return values
}

// readStat takes the single cell the aggregate produced, as text and as the
// number it was, so the measure's format can write it again — and the target
// beside it, when the statement folded one from a field.
func readStat(rows Rows) (string, *float64, *float64, error) {
	if !rows.Next() {
		// No row at all, which an aggregate should not do — but a stat that
		// renders nothing looks like a number that happens to be blank.
		return "—", nil, nil, nil
	}
	names, err := rows.Columns()
	if err != nil {
		return "", nil, nil, err
	}
	cells := make([]any, len(names))
	into := make([]any, len(names))
	for i := range cells {
		into[i] = &cells[i]
	}
	if err := rows.Scan(into...); err != nil {
		return "", nil, nil, err
	}
	var target *float64
	if len(cells) > 1 {
		if t, ok := number(cells[1]); ok {
			target = &t
		}
	}
	n, ok := number(cells[0])
	if !ok {
		// Nothing matched. Zero would be a claim; an em dash is the absence.
		return "—", nil, target, nil
	}
	return compact(n), &n, target, nil
}

// readSeries reads (bucket, value) pairs.
func readSeries(rows Rows, grain string) ([]Bar, error) {
	out := []Bar{}
	for rows.Next() {
		var label, value any
		if err := rows.Scan(&label, &value); err != nil {
			return nil, err
		}
		n, _ := number(value)
		out = append(out, Bar{Label: bucketLabel(label, grain), Value: n, Formatted: compact(n)})
	}
	return out, nil
}

// readTable reads every column as text.
func readTable(blk definition.Block, ds definition.Dataset, rows Rows) ([]Column, [][]string, error) {
	names, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	cols := headings(blk, ds, names)
	formats := make([]numberFormat, len(names))
	for i := range names {
		formats[i] = plainFormat
		if i < len(blk.Columns) {
			formats[i] = formatOf(ds, blk.Columns[i])
		}
	}

	out := [][]string{}
	// The figures under the cells, kept only when a column draws bars.
	var figures [][]*float64
	for rows.Next() {
		cells := make([]any, len(names))
		into := make([]any, len(names))
		for i := range cells {
			into[i] = &cells[i]
		}
		if err := rows.Scan(into...); err != nil {
			return nil, nil, err
		}
		row := make([]string, len(cells))
		for i, c := range cells {
			row[i] = tableCell(formats[i], c)
		}
		out = append(out, row)
		if len(blk.Bars) > 0 || len(blk.Heat) > 0 {
			figures = append(figures, figuresOf(cells))
		}
	}
	if len(blk.Bars) > 0 {
		dataBars(cols, blk, figures)
	}
	if len(blk.Heat) > 0 {
		heatCells(cols, blk, figures)
	}
	return cols, out, nil
}

// headings labels the columns from the dataset, so a table says "Customer"
// rather than "customer_name". The field name is the contract reports bind to;
// the label is what people read.
func headings(blk definition.Block, ds definition.Dataset, names []string) headers {
	cols := make(headers, 0, len(names))
	for i, name := range names {
		if i < len(blk.Columns) {
			name = blk.Columns[i]
		}
		col := Column{Label: name}
		if f, ok := ds.Field(name); ok {
			if f.Label != "" {
				col.Label = f.Label
			}
			if f.Role == definition.Measure {
				col.Align = "right"
			}
		}
		cols = append(cols, col)
	}
	return cols
}

// headers is a list of headings, so a caller wanting only the labels does not
// have to loop at the call site.
type headers []Column

func (c headers) labels() []string {
	out := make([]string, len(c))
	for i, col := range c {
		out[i] = col.Label
	}
	return out
}
