// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ChartType is which visualisation a chart block draws.

package definition

// ChartType is which visualisation a chart block draws.
//
// This is deliberately not a BlockKind — see blockkind.go. Adding a chart type
// here costs every renderer one case in one switch; adding a block kind costs
// them a new concept each.
//
// The type was a free string until this file existed, which meant the builder
// could emit `chart: line` for months while the viewer answered "line charts
// need a newer viewer", and nothing in between said so. A closed set turns that
// into a validation error at the point somebody writes it.
type ChartType string

const (
	BarChart ChartType = "bar"
	// ColumnChart is the bar chart stood up, for categories read left to
	// right: months, weeks, the steps of something.
	ColumnChart  ChartType = "column"
	LineChart    ChartType = "line"
	AreaChart    ChartType = "area"
	PieChart     ChartType = "pie"
	DonutChart   ChartType = "donut"
	ScatterChart ChartType = "scatter"
	BubbleChart  ChartType = "bubble"
	MapChart     ChartType = "map"

	ComboChart     ChartType = "combo"
	FunnelChart    ChartType = "funnel"
	WaterfallChart ChartType = "waterfall"
	HeatmapChart   ChartType = "heatmap"
	GaugeChart     ChartType = "gauge"
	TreemapChart   ChartType = "treemap"

	// RadarChart draws each category as a spoke and each series as a shape
	// through its values: a profile across a handful of measures.
	RadarChart ChartType = "radar"
	// BulletChart is a gauge's reading in a row's height, one per category:
	// a value, the target it is read against, and shades of how near.
	BulletChart ChartType = "bullet"
	// HistogramChart cuts a number's range into bins and counts the rows in
	// each: how a measure spreads, rather than what each category sums to.
	HistogramChart ChartType = "histogram"
	// BoxplotChart draws each category's spread: the middle half of its rows
	// as a box, its median across it, and whiskers to the rest.
	BoxplotChart ChartType = "boxplot"
	// SankeyChart draws how a measure flows from each category of x to each
	// of series: a band per pair, as thick as its share of the whole.
	SankeyChart ChartType = "sankey"
	// SunburstChart draws parts within parts as rings: series around the
	// middle, and each one's categories of x around it.
	SunburstChart ChartType = "sunburst"
	// CalendarChart draws a measure per day of a date, a year a row of weeks:
	// the shape of a working week and a season, which a line of the same
	// days smooths away.
	CalendarChart ChartType = "calendar"
	// ParetoChart ranks categories largest first as columns, with a line of
	// the running share of the whole against a scale of 0–100%: the few
	// causes, customers or products that make up most of it, and where the
	// long tail starts.
	ParetoChart ChartType = "pareto"
	// TimelineChart draws each category of x as a bar from its start date to
	// its end along a calendar: a roadmap, a project plan, a booking sheet —
	// what runs when, and what overlaps.
	TimelineChart ChartType = "timeline"
	// DumbbellChart draws each category of x as two dots on one scale joined
	// by a line: the first of two metrics and the second — last year and
	// this, the target and the outcome, before and after. The line's length
	// is the change, which two bars side by side make the reader work out.
	DumbbellChart ChartType = "dumbbell"
	// VarianceChart draws each category of x as a bar from nothing to the
	// gap between two metrics — the plan and the actual — coloured by
	// whether the gap is good news, with the gap as a share of the plan
	// beside it: the budget review's one question, which a pair of bars a
	// category leaves the reader to subtract.
	VarianceChart ChartType = "variance"
	// DivergingChart draws each category of x as one bar of its series'
	// shares, the first half of the levels left of a middle line and the
	// second half right of it, a middle level astride it: a survey's
	// disagree against agree, an NPS's detractors against promoters.
	DivergingChart ChartType = "diverging"
	// BumpChart draws each series' rank in each bucket of x, first at the
	// top, as a line from bucket to bucket: who led when, and who overtook
	// whom, which the values themselves bury under their scale.
	BumpChart ChartType = "bump"
	// ControlChart draws a measure over time as a line, with its average and
	// limits a few standard deviations either side, and marks the points
	// beyond them: a process chart's one question, whether this month is
	// noise or a signal worth asking about.
	ControlChart ChartType = "control"
	// CohortChart draws each cohort of x — the month a customer joined —
	// as a row, and each period of series since — months in — as a column,
	// each cell the cohort's measure then as a share of its first period:
	// a retention triangle, how many of each intake are still here.
	CohortChart ChartType = "cohort"
	// MarimekkoChart draws each category of x as a column as wide as its
	// share of the whole, split top to bottom into its series' shares: a
	// market map, where how big each segment is and who holds it read at
	// once.
	MarimekkoChart ChartType = "marimekko"
	// WaffleChart draws a hundred squares, ten by ten, each category of x
	// filling as many as its share in whole percent: a part of a whole a
	// reader can count, which a pie's angles make them estimate.
	WaffleChart ChartType = "waffle"
	// TreeChart draws each category of x as a box joined to the one series
	// names as its parent — who reports to whom, which unit sits in which —
	// left to right from the top, each box with its own measure and its
	// branch's: an org chart, a cost centre tree.
	TreeChart ChartType = "tree"
	// CandlestickChart draws each bucket of x as a candle from four metrics:
	// a body from where it opened to where it closed, coloured by which way
	// it went, and a wick from its low to its high — a price's period, its
	// direction and its range at once.
	CandlestickChart ChartType = "candlestick"
	// LollipopChart is a bar chart drawn with less ink: each category of x a
	// thin stem from nothing and a dot at its value. A long ranked list reads
	// as a list rather than a wall of solid bars.
	LollipopChart ChartType = "lollipop"
	// SlopeChart draws each series' value in the first bucket of x and the
	// last as two dots joined by a line, rising or falling: who grew and who
	// shrank between two periods, and by how much against the others, which
	// a line through every period between buries.
	SlopeChart ChartType = "slope"
	// ButterflyChart draws each category of x as two bars back to back from
	// a middle column of names, the first of two metrics to the left and the
	// second to the right, on one scale: men and women by age band, this
	// region against that one — a population pyramid, a tornado.
	ButterflyChart ChartType = "butterfly"
	// RadialChart draws each category of x as a ring, the largest outermost,
	// its arc swept from twelve o'clock as far as its value against the
	// largest's three quarters of a turn: a handful of categories at a
	// glance, for a dashboard's front page.
	RadialChart ChartType = "radial"
	// DensityChart draws how y's rows spread as a smooth curve, one for each
	// category of x laid over the others: where a number bunches and where it
	// thins out, which a histogram's bins chop into steps.
	DensityChart ChartType = "density"
	// ViolinChart draws each category of x as its density mirrored about a
	// middle line, standing along y's scale, with its middle half and median
	// inside: a box plot that shows where the rows are, two humps and all.
	ViolinChart ChartType = "violin"
	// RidgelineChart draws each category of x's density in a row of its own,
	// first at the top, each curve rising into the row behind it: many
	// categories' shapes in order — months, age bands — which laid over each
	// other are a tangle.
	RidgelineChart ChartType = "ridgeline"
	// BeeswarmChart draws each category of x's rows as dots up y's scale,
	// pushed sideways where they would overlap so the swarm is as wide as the
	// rows are thick: every row where there are a hundred or fewer, a
	// hundredth of them each where there are more.
	BeeswarmChart ChartType = "beeswarm"
	// EcdfChart draws each category of x as the share of its rows at or below
	// each value along the number's scale, a stepped line climbing from none
	// to all: where a quarter, a half, nine in ten of them are, read straight
	// off, and categories compared without bins or smoothing.
	EcdfChart ChartType = "ecdf"
	// DotplotChart cuts x's range into bins as a histogram does and stacks a
	// dot for each row in its bin — or for each few rows, the same number
	// each, where there are too many to stack — so the counts are dots to
	// tally rather than heights to read off a scale.
	DotplotChart ChartType = "dotplot"
)

// chartTypes is every type, in the order an error message should list them.
var chartTypes = []ChartType{
	BarChart, ColumnChart, LineChart, AreaChart, PieChart, DonutChart,
	ScatterChart, BubbleChart, MapChart,
	ComboChart, FunnelChart, WaterfallChart, HeatmapChart, GaugeChart, TreemapChart,
	RadarChart, BulletChart, HistogramChart, BoxplotChart, SankeyChart, SunburstChart,
	CalendarChart, ParetoChart, TimelineChart, DumbbellChart, VarianceChart,
	DivergingChart, BumpChart, ControlChart, CohortChart, MarimekkoChart,
	WaffleChart, TreeChart, CandlestickChart, LollipopChart, SlopeChart, ButterflyChart, RadialChart,
	DensityChart, ViolinChart, RidgelineChart, BeeswarmChart, EcdfChart, DotplotChart,
}

// Valid reports whether c is a type every renderer knows how to refuse or draw.
func (c ChartType) Valid() bool {
	for _, k := range chartTypes {
		if c == k {
			return true
		}
	}
	return false
}

// Categorical reports whether the chart buckets a dimension and folds a
// measure — one label, one number, which is what `x` and `y` mean for it.
func (c ChartType) Categorical() bool {
	switch c {
	case BarChart, ColumnChart, LineChart, AreaChart, PieChart, DonutChart,
		WaterfallChart, TreemapChart, HeatmapChart, RadarChart, SankeyChart, SunburstChart,
		CalendarChart, ParetoChart, DivergingChart, BumpChart, ControlChart, CohortChart, MarimekkoChart,
		WaffleChart, TreeChart, LollipopChart, SlopeChart, RadialChart:
		return true
	}
	return false
}

// Mixes reports whether the chart draws several measures together, each with
// its own mark — which is what a combo chart is.
func (c ChartType) Mixes() bool { return c == ComboChart }

// Metered reports whether the chart reads a list of measures rather than one.
//
// A combo always does. A funnel does when its stages are separate columns,
// which is how most warehouses model one — and does not when they are rows of
// a stage dimension, which is the other honest shape. Both are supported
// because both are what the data already looks like.
func (c ChartType) Metered() bool {
	return c == ComboChart || c == FunnelChart || c.Pairs() || c == CandlestickChart
}

// Pairs reports whether the chart reads exactly two metrics against each
// category of x: where a dumbbell runs from and to, the plan a variance is
// measured from and the actual it is measured to, and a butterfly's two sides.
func (c ChartType) Pairs() bool {
	return c == DumbbellChart || c == VarianceChart || c == ButterflyChart
}

// Gridded reports whether the chart needs two dimensions to place a value.
func (c ChartType) Gridded() bool { return c == HeatmapChart }

// Paired reports whether series is the chart's second dimension rather than
// an optional split — what each flow goes to, which ring a part sits in — so
// a chart of this type without one is refused rather than drawn as half of it.
func (c ChartType) Paired() bool {
	return c == HeatmapChart || c == SankeyChart || c == SunburstChart || c == DivergingChart ||
		c == BumpChart || c == CohortChart || c == MarimekkoChart || c == TreeChart || c == SlopeChart
}

// Folded reports whether the chart reads one number for the whole set, with no
// bucketing at all.
func (c ChartType) Folded() bool { return c == GaugeChart }

// Targeted reports whether the chart reads its values against a target: a
// gauge's one number, or each of a bullet chart's.
func (c ChartType) Targeted() bool { return c == GaugeChart || c == BulletChart }

// Ordinal reports whether the chart's categories have an order that carries
// meaning, so they take a one-hue ramp rather than eight identities.
//
// Swapping two funnel stages changes what the chart says; swapping two regions
// on a bar chart does not. That difference is the whole reason the ramp exists
// — a reader should see the sequence in the colour rather than have to read
// the labels left to right to discover there was one.
func (c ChartType) Ordinal() bool { return c == FunnelChart || c == TreemapChart }

// Ranked reports whether the chart's categories are read largest first
// whatever they are: a funnel and a treemap for their shape, a Pareto chart
// because its running share only means something added up that way, and a
// lollipop because a ranking is what it is drawn for, and a radial bar chart
// because its largest ring is the outermost.
func (c ChartType) Ranked() bool {
	return c.Ordinal() || c == ParetoChart || c == LollipopChart || c == RadialChart
}

// Diverging reports whether the chart's marks have a sign, so they take two
// hues either side of a neutral rather than one.
func (c ChartType) Diverging() bool { return c == WaterfallChart }

// Plots reports whether both axes are measures.
//
// Scatter is the chart type that broke the assumption baked into chartSQL:
// `x` is a dimension to GROUP BY everywhere else, and here it is a number to
// read per row. Asking the type rather than the field's role keeps that
// difference in one place.
func (c ChartType) Plots() bool { return c == ScatterChart || c == BubbleChart }

// Distributes reports whether the chart draws how a number's rows spread,
// read row by row in the database rather than folded per category: a
// histogram's bins, a box plot's quartiles.
func (c ChartType) Distributes() bool {
	return c.Binned() || c == BoxplotChart || c.Quantiles()
}

// Binned reports whether the chart cuts x's range into bins on round numbers
// and counts the rows in each: a histogram's columns, a dot plot's stacks.
func (c ChartType) Binned() bool { return c == HistogramChart || c == DotplotChart }

// Quantiles reports whether the chart draws a number's spread from its rows
// in a hundred ranked groups a category, read as a box plot reads them — y
// the number, x what it is split by — rather than folded to five numbers:
// a density's curve, a violin, a ridgeline's rows, a beeswarm's dots, a
// cumulative share's rises.
func (c ChartType) Quantiles() bool {
	return c == DensityChart || c == ViolinChart || c == RidgelineChart || c == BeeswarmChart ||
		c == EcdfChart
}

// Upright reports whether a chart drawn from quantiles stands its number up
// the side, its categories along the bottom as a box plot's are.
func (c ChartType) Upright() bool { return c == ViolinChart || c == BeeswarmChart }

// Divides reports whether the chart shows parts of a whole, so the whole is
// worth saying: a donut carries it in its middle.
func (c ChartType) Divides() bool { return c == PieChart || c == DonutChart }

// Geographic reports whether the chart reads coordinates rather than an axis.
func (c ChartType) Geographic() bool { return c == MapChart }

// Stacks reports whether a series dimension stacks rather than drawing beside.
//
// Pie and donut are already part-to-whole, so a series dimension on them would
// be a second whole with nowhere to go; line and scatter stack into a shape
// that reads as a total nobody measured.
func (c ChartType) Stacks() bool { return c == BarChart || c == ColumnChart || c == AreaChart }

// MultiSeries reports whether the type can draw more than one series at once.
func (c ChartType) MultiSeries() bool {
	switch c {
	case BarChart, ColumnChart, LineChart, AreaChart, ScatterChart, BubbleChart, RadarChart, LollipopChart:
		return true
	// A timeline colours its bars by series: a status, a team, a phase.
	case TimelineChart:
		return true
	// A heatmap's second dimension is not an alternative to one series, it is
	// the other axis of the grid — so `series` is required rather than
	// optional, as it is for where a sankey's flows go and which ring a
	// sunburst's parts sit in. A treemap nests with it: the outer rectangles
	// are the series and the inner ones are x.
	case HeatmapChart, TreemapChart, SankeyChart, SunburstChart, DivergingChart, BumpChart, CohortChart,
		MarimekkoChart, TreeChart, SlopeChart:
		return true
	// A map colours its points by category, on the layers that have not
	// already given colour to the value — which Block.validateMapSeries
	// checks, because it depends on the layers rather than on the type.
	case MapChart:
		return true
	}
	return false
}

// ChartTypeNames lists every valid type, for an error message or a form.
func ChartTypeNames() []string {
	out := make([]string, len(chartTypes))
	for i, c := range chartTypes {
		out[i] = string(c)
	}
	return out
}
