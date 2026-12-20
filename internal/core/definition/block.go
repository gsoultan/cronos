// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Block is one thing on a report.

package definition

// Block is one thing on a report.
//
// Dataset is per block. That is what replaced a separate Dashboard kind: a
// report whose blocks read different datasets *is* a dashboard, and giving it
// its own artifact kind only meant two things to learn — see
// docs/report-format.md.
//
// The fields are a union across the four kinds. A tagged union would be more
// precise and would make the YAML worse: authors write one flat mapping, and
// validateShape checks that a block only used the fields its kind reads.
type Block struct {
	Kind BlockKind `json:"kind" yaml:"kind"`
	// Dataset overrides the report's default. Empty means the report's.
	Dataset string `json:"dataset,omitempty" yaml:"dataset,omitempty"`
	// Width is how much of its row a chart takes; see BlockWidth.
	Width BlockWidth `json:"width,omitempty" yaml:"width,omitempty"`

	// Text.
	Style string `json:"style,omitempty" yaml:"style,omitempty"`
	Text  string `json:"text,omitempty" yaml:"text,omitempty"`

	// Stat. Value is a pivot's measure too.
	Label string     `json:"label,omitempty" yaml:"label,omitempty"`
	Value MeasureRef `json:"value,omitzero" yaml:"value,omitempty"`
	// Trend draws a stat's number over time under it, and reports its last
	// period against the one before. A stat's alone.
	Trend *Trend `json:"trend,omitempty" yaml:"trend,omitempty"`

	// Filter narrows this block alone — "of which, overdue".
	Filter string `json:"filter,omitempty" yaml:"filter,omitempty"`

	// Chart.
	Title string    `json:"title,omitempty" yaml:"title,omitempty"`
	Chart ChartType `json:"chart,omitempty" yaml:"chart,omitempty"`
	// X is a dimension to bucket by for a categorical chart, and a measure to
	// read per row for a scatter — see ChartType.Plots. XValue carries the
	// second reading, because one field cannot be both a DimensionRef and a
	// MeasureRef and pretending otherwise is how a grain ends up on a number.
	X      DimensionRef `json:"x,omitzero" yaml:"x,omitempty"`
	XValue MeasureRef   `json:"xValue,omitzero" yaml:"xValue,omitempty"`
	Y      MeasureRef   `json:"y,omitzero" yaml:"y,omitempty"`
	Series DimensionRef `json:"series,omitzero" yaml:"series,omitempty"`
	// Stacked draws a multi-series bar, column or area as one stack per bucket
	// rather than side by side — `true`, or `percent` for each part as its
	// share of the bucket. Refused on the types ChartType.Stacks rejects.
	Stacked Stacking `json:"stacked,omitempty" yaml:"stacked,omitempty"`
	// Facet draws a line, area or column chart split by series as small
	// multiples: one small chart per series, side by side on the one scale,
	// rather than every series tangled across one plot. See facet.go.
	Facet bool `json:"facet,omitempty" yaml:"facet,omitempty"`
	// Size is the measure a bubble's radius reads. A bubble without one is a
	// scatter, and says so rather than drawing every dot the same size.
	Size MeasureRef `json:"size,omitzero" yaml:"size,omitempty"`
	// Metrics is several measures against the same buckets — a combo chart's
	// bars and lines, or a funnel whose stages are separate columns. It
	// replaces `y` on the types that read it rather than joining it.
	Metrics []Metric `json:"metrics,omitempty" yaml:"metrics,omitempty"`
	// Target is what a gauge or a bullet chart measures its values against.
	Target Target `json:"target,omitzero" yaml:"target,omitempty"`
	// Bands are where a bullet chart's track changes shade, as fractions of
	// each row's target, ascending: `[0.6, 0.9]` shades below 60% darkest,
	// then to 90%, then the rest. Empty takes those two.
	Bands []float64 `json:"bands,omitempty" yaml:"bands,omitempty"`
	// Better is which way a variance chart's gap is good news: higher, the
	// default — revenue over plan — or lower, for a cost, whose rise over
	// budget is the bad kind.
	Better string `json:"better,omitempty" yaml:"better,omitempty"`
	// Levels orders a diverging chart's series, from the most negative to
	// the most positive: the first half drawn left of its middle line, the
	// second half right of it, and a middle level astride it. Values the
	// list leaves out follow it in the order they sort. Empty takes them in
	// the order they sort.
	Levels []string `json:"levels,omitempty" yaml:"levels,omitempty"`
	// Step draws a line or an area as steps: level until the next point, then
	// straight up or down to it — a price, a rate, a headcount, which hold
	// between changes rather than drift.
	Step bool `json:"step,omitempty" yaml:"step,omitempty"`
	// Smooth draws a line or an area as a curve through its points rather
	// than straight from one to the next. Monotone, so it never rises above
	// the higher of two neighbouring points or dips below the lower: a curve
	// that overshoots draws a peak that is in no row.
	Smooth bool `json:"smooth,omitempty" yaml:"smooth,omitempty"`
	// Forecast runs a line chart's straight-line trend this many periods past
	// its last, with the range the next values are likely to fall in. See
	// forecast.go.
	Forecast int `json:"forecast,omitempty" yaml:"forecast,omitempty"`
	// Sigma is how many standard deviations either side of its average a
	// control chart draws its limits: from one to six, and three when empty.
	Sigma float64 `json:"sigma,omitempty" yaml:"sigma,omitempty"`
	// Quadrants split a scatter or a bubble chart into four named boxes by a
	// line across each axis. See quadrants.go.
	Quadrants *Quadrants `json:"quadrants,omitempty" yaml:"quadrants,omitempty"`
	// Bins is about how many bins a histogram cuts its range into. They fall
	// on round numbers, so the count is near this rather than exactly it;
	// empty takes twelve.
	Bins int `json:"bins,omitempty" yaml:"bins,omitempty"`
	// Start and End are the dates each of a timeline's rows runs between:
	// the earliest start and the latest end of the rows of each x.
	Start DimensionRef `json:"start,omitzero" yaml:"start,omitempty"`
	End   DimensionRef `json:"end,omitzero" yaml:"end,omitempty"`
	// Today draws a timeline's present day across it, when the calendar
	// reaches it: what is late, what is under way and what is still to come
	// read against one line rather than against the reader's own date.
	Today bool `json:"today,omitempty" yaml:"today,omitempty"`
	// References are lines across the chart's value scale — a target, a
	// threshold, the average of the marks — see reference.go.
	References []Reference `json:"references,omitempty" yaml:"references,omitempty"`
	// Map is the geography a map block reads.
	Map *MapSpec `json:"map,omitempty" yaml:"map,omitempty"`

	// Table.
	Columns   []string  `json:"columns,omitempty" yaml:"columns,omitempty"`
	Sort      []SortKey `json:"sort,omitempty" yaml:"sort,omitempty"`
	PageSize  int       `json:"pageSize,omitempty" yaml:"pageSize,omitempty"`
	GroupBy   string    `json:"groupBy,omitempty" yaml:"groupBy,omitempty"`
	PageBreak string    `json:"pageBreak,omitempty" yaml:"pageBreak,omitempty"`
	Subtotals []string  `json:"subtotals,omitempty" yaml:"subtotals,omitempty"`
	// Bars are the columns whose cells carry a data bar: the figure drawn
	// behind itself, as long as its share of the column's largest. See
	// databars.go.
	Bars []string `json:"bars,omitempty" yaml:"bars,omitempty"`
	// Heat are the columns whose cells are coloured by their figure, each
	// on the heatmap's ramp against the rest of its column. See heat.go.
	Heat []string `json:"heat,omitempty" yaml:"heat,omitempty"`

	// Pivot is the two dimensions a pivot crosses.
	Pivot *Pivot `json:"pivot,omitempty" yaml:"pivot,omitempty"`
}

// DefaultPageSize is what a table returns when the author did not say.
//
// A number rather than everything: a block with no limit is how a report that
// worked on ten thousand rows falls over on ten million, and the author who
// wrote it will not be the one holding it.
const DefaultPageSize = 100

// Rows is the page size to actually use.
func (b Block) Rows() int {
	if b.PageSize > 0 {
		return b.PageSize
	}
	return DefaultPageSize
}

// DatasetFor resolves the block's dataset against the report's default.
func (b Block) DatasetFor(reportDefault string) string {
	if b.Dataset != "" {
		return b.Dataset
	}
	return reportDefault
}

// Heading is what a viewer labels the block with, whichever field carried it.
func (b Block) Heading() string {
	if b.Title != "" {
		return b.Title
	}
	return b.Label
}
