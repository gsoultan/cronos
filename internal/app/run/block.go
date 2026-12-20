// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Block is one rendered thing on a report.

package run

// Block is one rendered thing on a report.
//
// One struct across the kinds rather than a union, because this is JSON: a
// discriminated union would arrive in a browser as the same flat object with a
// kind field, and pretending otherwise in Go only adds a layer that has to be
// flattened again on the way out.
type Block struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
	// Style is how a text block is set: a heading over the blocks after it,
	// or a note. Empty on every other kind.
	Style string `json:"style,omitempty"`

	// Stat.
	Value string `json:"value,omitempty"`
	// Trend is a stat's measure per period, oldest first, and Delta its last
	// period against the one before.
	Trend []Bar  `json:"trend,omitempty"`
	Delta *Delta `json:"delta,omitempty"`
	// Goal is a stat's figure against its target, when it has one.
	Goal *Goal `json:"goal,omitempty"`

	// Chart. Kind stays "chart" and the type travels beside it, so a line
	// chart later is a new value here rather than a new kind every renderer
	// has to learn.
	Chart string `json:"chart,omitempty"`
	// Width is how much of its row the author gave a chart: "full", "half",
	// or empty for the viewer's own choice.
	Width string `json:"width,omitempty"`
	// Never omitempty. A nil slice would drop the key entirely, and a viewer
	// reading `series.map` on a report that matched no rows crashes on the
	// emptiest, most ordinary case there is. An empty array is data; a missing
	// field is a question.
	//
	// Empty, rather than absent, on the chart types that carry their points in
	// one of the fields below instead. The rule is the same one: `series` is
	// the chart kind's collection, so it is always there.
	Series []Bar `json:"series"`
	// Groups is one entry per series when the block splits by a dimension.
	Groups []Group `json:"groups,omitempty"`
	// Stacked says a multi-series bar or area is drawn as one stack per
	// bucket. A property of the drawing rather than of the data, which is why
	// it travels beside the groups instead of being inferred from them.
	Stacked bool `json:"stacked,omitempty"`
	// Percent says each part of a stack is drawn as its share of its bucket,
	// against a scale of percentages. The values are still the values: the
	// shares are worked out where they are drawn, from the parts on show.
	Percent bool `json:"percent,omitempty"`
	// Facets says the groups are drawn as small multiples, a small chart
	// each, all against YAxis — one scale, so the panels compare.
	Facets bool `json:"facets,omitempty"`
	// Totals is the height of each stack, one per bucket, formatted.
	//
	// Sent rather than added up in the viewer. A viewer summing the segments
	// has the numbers but not the currency or the rounding, so the figure it
	// writes beside a stack is the one number on the report this engine did
	// not format — and the first to disagree with the PDF.
	Totals []Bar `json:"totals,omitempty"`
	// Points are the dots of a scatter or a bubble, with the scales to place
	// them against.
	Points []Point `json:"points,omitempty"`
	XAxis  *Axis   `json:"xAxis,omitempty"`
	YAxis  *Axis   `json:"yAxis,omitempty"`
	// Candles are a candlestick chart's periods, read against YAxis.
	Candles []Candle `json:"candles,omitempty"`
	// Tree is a tree chart's boxes and where each sits.
	Tree *Tree `json:"tree,omitempty"`
	// Squares are a waffle's categories, each with its count of a hundred.
	Squares []Square `json:"squares,omitempty"`
	// Segments are a marimekko's columns, each as wide as its share of the whole.
	Segments []Segment `json:"segments,omitempty"`
	// Step says a line or an area is drawn as steps.
	Step bool `json:"step,omitempty"`
	// Smooth says a line or an area is drawn as a monotone curve.
	Smooth bool `json:"smooth,omitempty"`
	// Forecast is a line's trend along its buckets and past the last one.
	Forecast *Forecast `json:"forecast,omitempty"`
	// Limits are a control chart's average and band, read against YAxis, and
	// Outside the indexes of its points beyond them.
	Limits  *Limits `json:"limits,omitempty"`
	Outside []int   `json:"outside,omitempty"`
	// Quadrants split a plot into four boxes, read against XAxis and YAxis.
	Quadrants *Quadrants `json:"quadrants,omitempty"`
	// Picks are the report filters a click on this chart sets, in a browser.
	Picks []ChartPick `json:"picks,omitempty"`
	// Drill says a click on a mark can open the rows behind it, in a browser.
	Drill *Drill `json:"drill,omitempty"`
	// Map is every layer a map block draws.
	Map *GeoMap `json:"map,omitempty"`
	// Tracks is one entry per measure of a combo chart.
	Tracks []Track `json:"tracks,omitempty"`
	// Axis2 is the second scale, when a measure opted out of the shared one.
	Axis2 *Axis `json:"axis2,omitempty"`
	// Stages, Steps, Cells and Rects are the funnel, the waterfall, the
	// heatmap and the treemap. One field each rather than a shared list of
	// anonymous marks: what a stage carries and what a step carries have
	// almost nothing in common, and a union of them would be a struct whose
	// meaning depended on a field two levels up.
	Stages []Stage `json:"stages,omitempty"`
	Steps  []Step  `json:"steps,omitempty"`
	Cells  []Cell  `json:"cells,omitempty"`
	Rects  []Rect  `json:"rects,omitempty"`
	// Rows and Columns label a heatmap's grid, in draw order.
	HeatRows    []string `json:"heatRows,omitempty"`
	HeatColumns []string `json:"heatColumns,omitempty"`
	// Gauge is one number against a target.
	Gauge *Gauge `json:"gauge,omitempty"`
	// Bullets are a bullet chart's rows, read along XAxis, and Bands the
	// fractions of each row's target its track changes shade at.
	Bullets []Bullet  `json:"bullets,omitempty"`
	Bands   []float64 `json:"bands,omitempty"`
	// Bins are a histogram's, read along XAxis; Boxes a box plot's, one a
	// category, read against YAxis.
	Bins  []Bin `json:"bins,omitempty"`
	Boxes []Box `json:"boxes,omitempty"`
	// PerDot is how many rows each of a dot plot's dots stands for: one,
	// or a round number where the fullest bin has too many to stack.
	PerDot int `json:"perDot,omitempty"`
	// Spreads are a chart's drawn from quantiles, one a category: a
	// density's curves along XAxis, a violin's up YAxis.
	Spreads []Spread `json:"spreads,omitempty"`
	// Sankey is a flow chart, laid out.
	Sankey *Sankey `json:"sankey,omitempty"`
	// Dumbbells are a dumbbell chart's rows, read along XAxis, and Ends the
	// two metrics' names, the one each row runs from first.
	Dumbbells []Dumbbell `json:"dumbbells,omitempty"`
	Ends      []string   `json:"ends,omitempty"`
	// Variances are a variance chart's rows, each gap read along XAxis from
	// nothing, and Ends the plan's and the actual's names, in that order.
	Variances []Variance `json:"variances,omitempty"`
	// Divergences are a diverging chart's rows, each part placed along
	// XAxis, a share scale through nothing; Levels its levels in order,
	// each with its tone.
	Divergences []Divergence `json:"divergences,omitempty"`
	Levels      []Level      `json:"levels,omitempty"`
	// Spans are a timeline's bars, read along XAxis, which is days.
	Spans []Span `json:"spans,omitempty"`
	// Today is the present day across a timeline, placed on XAxis in days,
	// when the calendar reaches it.
	Today *RefLine `json:"today,omitempty"`
	// Days are a calendar's, in date order.
	Days []Day `json:"days,omitempty"`
	// References are lines across the value scale — a target, an average —
	// each placed against YAxis, which reaches every one of them.
	References []RefLine `json:"references,omitempty"`

	// Table. Also never omitempty, for the same reason.
	Columns []Column   `json:"columns"`
	Rows    [][]string `json:"rows"`
	// Total is how many rows matched, which may exceed those returned. Saying
	// so beats letting someone conclude the report is wrong because they
	// counted fifty of twelve hundred.
	Total int `json:"total,omitempty"`

	Coverage *Coverage `json:"coverage,omitempty"`

	// figure is a stat's number before it was written, so its measure's
	// format can write it again. Not sent: Value is what a viewer shows.
	figure *float64
}
