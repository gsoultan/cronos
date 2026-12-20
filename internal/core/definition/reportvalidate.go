// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Validates a report: its outputs, blocks, charts, maps and basemaps.

package definition

import "fmt"

// Validate reports every reason the report cannot be stored.
//
// It cannot check that a block's field exists — that needs the datasets, which
// this package deliberately does not reach for. query.CheckReport does it
// where both are in hand.
func (r Report) Validate() error {
	if !slug.MatchString(r.Name) {
		return fmt.Errorf("%w: name %q must be lowercase letters, digits and dashes", ErrInvalid, r.Name)
	}
	if len(r.Outputs) == 0 {
		return fmt.Errorf("%w: report %q has no outputs", ErrInvalid, r.Name)
	}
	for _, f := range r.Filters {
		if err := f.Validate(); err != nil {
			return err
		}
	}
	for param := range r.Params {
		if _, ok := r.paramNamed(param); !ok {
			return fmt.Errorf("%w: report %q overrides param %q, which is not an identifier",
				ErrInvalid, r.Name, param)
		}
	}
	if err := r.validateLive(); err != nil {
		return err
	}
	if err := r.validateColors(); err != nil {
		return err
	}
	return r.validateOutputs()
}

func (r Report) paramNamed(name string) (string, bool) {
	return name, identifier.MatchString(name)
}

func (r Report) validateOutputs() error {
	seen := map[string]bool{}
	for _, o := range r.Outputs {
		switch {
		case o.Name == "":
			return fmt.Errorf("%w: report %q has an output with no name", ErrInvalid, r.Name)
		case seen[o.Name]:
			return fmt.Errorf("%w: report %q has two outputs called %q", ErrInvalid, r.Name, o.Name)
		case !o.Renderer.Valid():
			return fmt.Errorf("%w: output %q has renderer %q, want interactive, paginated or spreadsheet",
				ErrInvalid, o.Name, o.Renderer)
		}
		seen[o.Name] = true
		if err := o.validate(r.Dataset); err != nil {
			return err
		}
	}
	return nil
}

func (o Output) validate(reportDefault string) error {
	if o.Renderer == Spreadsheet {
		if len(o.Sheets) == 0 {
			return fmt.Errorf("%w: spreadsheet output %q has no sheets", ErrInvalid, o.Name)
		}
		for i, s := range o.Sheets {
			if err := s.validate(o.Name, i); err != nil {
				return err
			}
		}
		return nil
	}
	if err := o.Header.validate(o.Name, "header"); err != nil {
		return err
	}
	if err := o.Footer.validate(o.Name, "footer"); err != nil {
		return err
	}
	if len(o.Layout) == 0 {
		// An output with no layout renders an empty document, which looks like
		// a report that found no data rather than one that was never written.
		return fmt.Errorf("%w: output %q has an empty layout", ErrInvalid, o.Name)
	}
	for i, b := range o.Layout {
		if err := b.validate(o.Name, i, reportDefault); err != nil {
			return err
		}
	}
	return o.validateBasemaps()
}

// validateBasemaps refuses a Google basemap drawn beside anybody else's.
//
// Google's Maps Service Terms forbid its content "with or near a non-Google
// Map" (3.2.3(e)), and one output is one screen: a Google map in the first
// block and an OpenStreetMap one in the third is exactly that, in the one
// place a reader sees them together. Caught here, where the author can pick,
// rather than by a letter to our customer.
func (o Output) validateBasemaps() error {
	google := -1
	var other string
	for i, b := range o.Layout {
		if b.Map == nil || b.Map.Basemap == nil {
			continue
		}
		switch bm := b.Map.Basemap; {
		case bm.Provider == GoogleMaps:
			// An index and not the title. A block needs no title, and the
			// title was what this checked for — so an untitled Google map
			// passed beside anybody's.
			google = i
		case bm.Provider != "":
			other = bm.Provider.Title()
		default:
			other = "a url basemap"
		}
	}
	if google >= 0 && other != "" {
		return fmt.Errorf("%w: output %q draws Google Maps in block %d beside %s, which "+
			"Google's terms forbid on one screen — give every map in it the same "+
			"provider", ErrInvalid, o.Name, google, other)
	}
	return nil
}

func (b Block) validate(output string, i int, reportDefault string) error {
	switch {
	case !b.Kind.Valid():
		return fmt.Errorf("%w: %s block %d has kind %q, want stat, chart, table, pivot or text",
			ErrInvalid, output, i, b.Kind)
	case b.Kind != TextBlock && b.DatasetFor(reportDefault) == "":
		// Nothing to read. Rendering it empty would look like no data.
		return fmt.Errorf("%w: %s block %d names no dataset and the report has no default",
			ErrInvalid, output, i)
	case b.PageSize < 0:
		return fmt.Errorf("%w: %s block %d has a negative pageSize", ErrInvalid, output, i)
	}
	if err := b.validateWidth(output, i); err != nil {
		return err
	}
	return b.validateShape(output, i)
}

// validateShape checks the fields each kind actually reads. A stat with no
// field renders a blank tile rather than failing, which is the worst outcome:
// it looks like an answer.
func (b Block) validateShape(output string, i int) error {
	if b.Trend != nil && b.Kind != StatBlock {
		return fmt.Errorf("%w: %s %s %d has a trend, which only a stat draws", ErrInvalid, output, b.Kind, i)
	}
	if len(b.Bars) > 0 && b.Kind != TableBlock {
		return fmt.Errorf("%w: %s %s %d has bars:, which only a table draws", ErrInvalid, output, b.Kind, i)
	}
	if len(b.Heat) > 0 && b.Kind != TableBlock {
		return fmt.Errorf("%w: %s %s %d has heat:, which only a table draws", ErrInvalid, output, b.Kind, i)
	}
	if b.Pivot != nil && b.Kind != PivotBlock {
		return fmt.Errorf("%w: %s %s %d has a pivot:, which only a pivot reads — set kind: pivot",
			ErrInvalid, output, b.Kind, i)
	}
	switch b.Kind {
	case StatBlock:
		if b.Value.Field == "" {
			return fmt.Errorf("%w: %s stat %d measures no field", ErrInvalid, output, i)
		}
		if b.Target.Set() {
			if err := b.Target.validate(output, i, "stat"); err != nil {
				return err
			}
		}
		if b.Trend != nil {
			return b.Trend.validate(output, i)
		}
	case ChartBlock:
		return b.validateChart(output, i)
	case TableBlock:
		if len(b.Columns) == 0 {
			return fmt.Errorf("%w: %s table %d lists no columns", ErrInvalid, output, i)
		}
		if err := b.validateBars(output, i); err != nil {
			return err
		}
		return b.validateHeat(output, i)
	case PivotBlock:
		return b.validatePivot(output, i)
	case TextBlock:
		if b.Text == "" {
			return fmt.Errorf("%w: %s text %d has no text", ErrInvalid, output, i)
		}
		if _, ok := textStyles[b.Style]; !ok {
			return fmt.Errorf("%w: %s text %d has style %q, want heading or note",
				ErrInvalid, output, i, b.Style)
		}
	}
	return nil
}

// validateChart checks the fields the chart's own type reads.
//
// The type used to be an unchecked string, so `chart: pie` stored cleanly and
// failed at the viewer months later as "pie charts need a newer viewer" — a
// message that blames the reader's browser for the author's typo.
func (b Block) validateChart(output string, i int) error {
	if err := b.validateChartFields(output, i); err != nil {
		return err
	}
	if err := b.validateFacet(output, i); err != nil {
		return err
	}
	if err := b.validateReferences(output, i); err != nil {
		return err
	}
	if err := b.validateQuadrants(output, i); err != nil {
		return err
	}
	if err := b.validateSigma(output, i); err != nil {
		return err
	}
	if err := b.validateForecast(output, i); err != nil {
		return err
	}
	switch {
	case b.Chart.Geographic():
		return b.validateMap(output, i)
	case b.Chart.Plots():
		return b.validatePlot(output, i)
	case b.Chart.Folded():
		return b.validateGauge(output, i)
	case b.Chart == BulletChart:
		return b.validateBullet(output, i)
	case b.Chart.Distributes():
		return b.validateSpread(output, i)
	case b.Chart == TimelineChart:
		return b.validateTimeline(output, i)
	case len(b.Metrics) > 0:
		return b.validateMetrics(output, i)
	}
	if b.Chart.Metered() && b.Chart == ComboChart {
		return fmt.Errorf("%w: %s chart %d is a combo, which draws a list of metrics — "+
			"set metrics rather than y", ErrInvalid, output, i)
	}
	if b.Chart.Pairs() {
		return b.validatePair(output, i)
	}
	if b.Chart == CandlestickChart {
		return b.validateCandle(output, i)
	}
	if b.X.Field == "" || b.Y.Field == "" {
		return fmt.Errorf("%w: %s chart %d needs both x and y", ErrInvalid, output, i)
	}
	if b.Chart == CalendarChart && b.X.Grain != "" && b.X.Grain != "day" {
		// A calendar's cells are days: a week or a month of them is a column
		// chart's bucket, drawn as one square among thirty.
		return fmt.Errorf("%w: %s calendar %d buckets %q by %s — a calendar draws days",
			ErrInvalid, output, i, b.X.Field, b.X.Grain)
	}
	if b.Chart.Paired() && b.Series.Field == "" {
		// The second dimension is the other axis of the grid, not an optional
		// split: a heatmap with one dimension is a bar chart wearing squares,
		// a sankey with one flows nowhere, and a sunburst with one is a donut.
		return fmt.Errorf("%w: %s chart %d is a %s, which needs series for its second "+
			"dimension", ErrInvalid, output, i, b.Chart)
	}
	return nil
}

// validateChartFields checks the type, and each field against whether the
// type reads it at all.
func (b Block) validateChartFields(output string, i int) error {
	switch {
	case b.Chart == "":
		return fmt.Errorf("%w: %s chart %d does not say what kind of chart — want one of %v",
			ErrInvalid, output, i, ChartTypeNames())
	case !b.Chart.Valid():
		return fmt.Errorf("%w: %s chart %d is a %q chart, want one of %v",
			ErrInvalid, output, i, b.Chart, ChartTypeNames())
	case b.Series.Field != "" && !b.Chart.MultiSeries():
		return fmt.Errorf("%w: %s chart %d splits by series, which a %s chart cannot draw",
			ErrInvalid, output, i, b.Chart)
	case b.Stacked.On() && !b.Chart.Stacks():
		return fmt.Errorf("%w: %s chart %d is stacked, which a %s chart cannot be",
			ErrInvalid, output, i, b.Chart)
	case b.Stacked.Shares() && b.Chart == AreaChart:
		return fmt.Errorf("%w: %s chart %d is stacked to its whole, which a bar or a column "+
			"chart draws and an area chart does not yet — stack it with true", ErrInvalid, output, i)
	case b.Target.Set() && !b.Chart.Targeted():
		return fmt.Errorf("%w: %s chart %d sets a target, which only a gauge or a bullet "+
			"chart reads", ErrInvalid, output, i)
	case b.Today && b.Chart != TimelineChart:
		return fmt.Errorf("%w: %s chart %d draws today, which only a timeline does", ErrInvalid, output, i)
	case (b.Start.Field != "" || b.End.Field != "") && b.Chart != TimelineChart:
		return fmt.Errorf("%w: %s chart %d sets a start or an end, which only a timeline "+
			"reads", ErrInvalid, output, i)
	case b.Better != "" && b.Chart != VarianceChart:
		return fmt.Errorf("%w: %s chart %d says which way is better, which only a variance "+
			"chart reads", ErrInvalid, output, i)
	case b.Better != "" && b.Better != "higher" && b.Better != "lower":
		return fmt.Errorf("%w: %s chart %d says better is %q, want higher or lower",
			ErrInvalid, output, i, b.Better)
	case len(b.Levels) > 0 && b.Chart != DivergingChart:
		return fmt.Errorf("%w: %s chart %d lists levels, which order a diverging chart's "+
			"series and a %s chart has none", ErrInvalid, output, i, b.Chart)
	case len(b.Levels) > 0:
		return b.validateLevels(output, i)
	case len(b.Bands) > 0 && b.Chart != BulletChart:
		return fmt.Errorf("%w: %s chart %d sets bands, which shade a bullet chart's track "+
			"and a %s chart has none", ErrInvalid, output, i, b.Chart)
	case b.Bins != 0 && !b.Chart.Binned():
		return fmt.Errorf("%w: %s chart %d sets bins, which cut a histogram's range and a %s "+
			"chart has none", ErrInvalid, output, i, b.Chart)
	case b.Stacked.On() && b.Series.Field == "":
		// One series stacked against nothing is the same drawing, so this is
		// always a mistake rather than a no-op worth honouring silently.
		return fmt.Errorf("%w: %s chart %d is stacked but splits by no series",
			ErrInvalid, output, i)
	}
	return b.validateTrace(output, i)
}

// validateTrace checks how a line runs between its points: in steps, as a
// curve, or straight — and only on a chart that draws one.
func (b Block) validateTrace(output string, i int) error {
	lined := b.Chart == LineChart || b.Chart == AreaChart
	switch {
	case b.Step && !lined:
		return fmt.Errorf("%w: %s chart %d draws steps, which only a line or an area chart does",
			ErrInvalid, output, i)
	case b.Smooth && !lined:
		return fmt.Errorf("%w: %s chart %d is smoothed, which only a line or an area chart is",
			ErrInvalid, output, i)
	case b.Smooth && b.Step:
		return fmt.Errorf("%w: %s chart %d is both smoothed and stepped — a line holds "+
			"between changes or drifts through them, so choose one", ErrInvalid, output, i)
	}
	return nil
}

// validateSpread checks a histogram, a box plot or a chart read from
// quantiles, which read a number row by row: a histogram the number along x,
// the others y's in each category of x.
func (b Block) validateSpread(output string, i int) error {
	switch {
	case len(b.Metrics) > 0:
		return fmt.Errorf("%w: %s %s %d lists metrics — it reads one number's rows",
			ErrInvalid, output, b.Chart, i)
	case b.Chart.Binned() && b.X.Field == "":
		return fmt.Errorf("%w: %s %s %d bins no field — x names the number it bins",
			ErrInvalid, output, b.Chart, i)
	case b.Chart.Binned() && b.X.Grain != "":
		return fmt.Errorf("%w: %s %s %d bins %q by %s — a %[3]s bins a number, "+
			"and a date bucketed by %[6]s is a column chart", ErrInvalid, output, b.Chart, i, b.X.Field, b.X.Grain)
	case b.Chart.Binned() && b.Bins != 0 && (b.Bins < 2 || b.Bins > MaxBins):
		return fmt.Errorf("%w: %s %s %d asks for %d bins — want 2 to %d",
			ErrInvalid, output, b.Chart, i, b.Bins, MaxBins)
	case b.Chart == DotplotChart && b.Y.Field != "":
		// A dot is a row: a dot for a sum of rows would be a column chart
		// drawn in beads.
		return fmt.Errorf("%w: %s dotplot %d measures %q — a dot plot counts rows, so it "+
			"takes no y; a histogram folds a measure", ErrInvalid, output, i, b.Y.Field)
	case b.Chart == BoxplotChart && b.Y.Field == "":
		return fmt.Errorf("%w: %s box plot %d measures no field — y names the number whose "+
			"spread it draws", ErrInvalid, output, i)
	case b.Chart.Quantiles() && b.Y.Field == "":
		return fmt.Errorf("%w: %s %s chart %d measures no field — y names the number whose "+
			"spread it draws", ErrInvalid, output, b.Chart, i)
	case b.Chart.Quantiles() && b.Y.Aggregate != "":
		return fmt.Errorf("%w: %s %s chart %d folds y with %s — it reads every row's value, "+
			"so y takes no aggregate", ErrInvalid, output, b.Chart, i, b.Y.Aggregate)
	case b.Chart == BoxplotChart && b.Y.Aggregate != "":
		// A quartile of sums is a quartile of whatever the grouping made,
		// which is not the spread anybody asked about.
		return fmt.Errorf("%w: %s box plot %d folds y with %s — a box plot reads every row's "+
			"value, so y takes no aggregate", ErrInvalid, output, i, b.Y.Aggregate)
	}
	return nil
}

// MaxBins is the most bins a histogram cuts: past it a bin is a sliver, and
// the chart is the rows again.
const MaxBins = 60

// validateMetrics checks a chart that reads a list of measures.
func (b Block) validateMetrics(output string, i int) error {
	if !b.Chart.Metered() {
		return fmt.Errorf("%w: %s chart %d lists metrics, which a %s chart does not read — "+
			"use y", ErrInvalid, output, i, b.Chart)
	}
	if b.Y.Field != "" {
		// Both would mean two answers to "what does this chart measure", and
		// honouring one silently makes the other look honoured.
		return fmt.Errorf("%w: %s chart %d sets both y and metrics", ErrInvalid, output, i)
	}
	mixes := b.Chart.Mixes()
	if b.Chart.Pairs() {
		return b.validatePair(output, i)
	}
	if b.Chart == CandlestickChart {
		return b.validateCandle(output, i)
	}
	if mixes && len(b.Metrics) < 2 {
		return fmt.Errorf("%w: %s chart %d is a combo, which is two or more measures drawn "+
			"together — with one it is whichever chart that measure asked for",
			ErrInvalid, output, i)
	}
	for _, m := range b.Metrics {
		if err := m.validate(output, i, mixes); err != nil {
			return err
		}
	}
	// A combo puts its measures against buckets; a funnel's metrics *are* the
	// stages, so it has no x at all.
	if mixes && b.X.Field == "" {
		return fmt.Errorf("%w: %s chart %d needs x to say what its measures are drawn against",
			ErrInvalid, output, i)
	}
	if !mixes && b.X.Field != "" {
		return fmt.Errorf("%w: %s chart %d lists its stages as metrics, so x has nothing "+
			"to bucket", ErrInvalid, output, i)
	}
	return nil
}

// validateGauge checks a gauge, which folds the whole set to one number and
// reads it against a target.
func (b Block) validateGauge(output string, i int) error {
	switch {
	case b.Y.Field == "":
		return fmt.Errorf("%w: %s gauge %d measures no field", ErrInvalid, output, i)
	case b.X.Field != "":
		return fmt.Errorf("%w: %s gauge %d groups by %q — a gauge is one number, and "+
			"bucketing it would draw several", ErrInvalid, output, i, b.X.Field)
	}
	return b.Target.validate(output, i, "gauge")
}

// validateBullet checks a bullet chart: a measure against a target, once for
// the whole set or once for each of x's categories.
func (b Block) validateBullet(output string, i int) error {
	switch {
	case b.Y.Field == "":
		return fmt.Errorf("%w: %s bullet chart %d measures no field", ErrInvalid, output, i)
	case len(b.Metrics) > 0:
		return fmt.Errorf("%w: %s bullet chart %d lists metrics — it reads y against its "+
			"target", ErrInvalid, output, i)
	}
	if err := b.Target.validate(output, i, "bullet chart"); err != nil {
		return err
	}
	if len(b.Bands) > 2 {
		return fmt.Errorf("%w: %s bullet chart %d sets %d bands — a track has three shades, "+
			"so two places where they change", ErrInvalid, output, i, len(b.Bands))
	}
	for k, f := range b.Bands {
		if f <= 0 || (k > 0 && f <= b.Bands[k-1]) {
			return fmt.Errorf("%w: %s bullet chart %d has bands %v — want fractions of the "+
				"target above nothing, ascending, like [0.6, 0.9]", ErrInvalid, output, i, b.Bands)
		}
	}
	return nil
}

// validatePlot checks a scatter or bubble, whose x is a number and not a bucket.
func (b Block) validatePlot(output string, i int) error {
	switch {
	case b.X.Field == "":
		// One dot per category, not one per row. A scatter of raw observations
		// is a scatter of however many rows the dataset has, which is the one
		// number nobody bounded — and a browser asked to draw four million
		// circles is a tab that stops responding.
		return fmt.Errorf("%w: %s chart %d needs x to name what each dot is",
			ErrInvalid, output, i)
	case b.XValue.Field == "":
		return fmt.Errorf("%w: %s chart %d is a %s, so its horizontal axis is a measure — "+
			"set xValue rather than x", ErrInvalid, output, i, b.Chart)
	case b.Y.Field == "":
		return fmt.Errorf("%w: %s chart %d needs a y measure", ErrInvalid, output, i)
	case b.X.Grain != "":
		return fmt.Errorf("%w: %s chart %d sets a grain, which buckets a date — "+
			"a %s reads x as a number", ErrInvalid, output, i, b.Chart)
	case b.Chart == BubbleChart && b.Size.Field == "":
		return fmt.Errorf("%w: %s chart %d is a bubble, which sizes each dot by a "+
			"measure — set size, or use a scatter", ErrInvalid, output, i)
	case b.Chart == ScatterChart && b.Size.Field != "":
		return fmt.Errorf("%w: %s chart %d sets a size, which a scatter draws every "+
			"dot the same regardless — use a bubble", ErrInvalid, output, i)
	}
	return nil
}

// validateMap checks a map, whose axes are coordinates.
func (b Block) validateMap(output string, i int) error {
	if b.Map == nil {
		return fmt.Errorf("%w: %s chart %d is a map but has no map: block saying "+
			"what geography it reads", ErrInvalid, output, i)
	}
	if b.Y.Field == "" {
		// Every layer colours or sizes by something. A map with no measure is
		// an atlas, and this is a reporting tool.
		return fmt.Errorf("%w: %s map %d needs a y measure to colour by", ErrInvalid, output, i)
	}
	if b.Map.geometric() && b.Labels() == "" {
		// An unlabelled choropleth is a set of coloured shapes with no way to
		// say which is which, in a legend or a tooltip or an export.
		return fmt.Errorf("%w: %s map %d draws the geometry field but names nothing "+
			"to label it — set x, or map.region", ErrInvalid, output, i)
	}
	if err := b.validateMapSeries(output, i); err != nil {
		return err
	}
	if err := b.validateFold(output, i); err != nil {
		return err
	}
	if err := b.Map.Validate(output, i); err != nil {
		return err
	}
	return b.validateOverlays(output, i)
}

// validateOverlays checks each dataset drawn over the map as the map it is.
func (b Block) validateOverlays(output string, i int) error {
	if len(b.Map.Overlays) > MaxOverlays {
		return fmt.Errorf("%w: %s map %d draws %d overlays, and a map holds %d",
			ErrInvalid, output, i, len(b.Map.Overlays), MaxOverlays)
	}
	for j, ov := range b.OverlaysFor("") {
		where := fmt.Sprintf("%s map %d overlay", output, i)
		switch {
		case ov.Map == nil:
			return fmt.Errorf("%w: %s %d has no map: block saying what geography it reads",
				ErrInvalid, where, j)
		case ov.Map.Basemap != nil:
			return fmt.Errorf("%w: %s %d sets a basemap — an overlay is drawn over the "+
				"map's own, and two basemaps on one map is one hidden under the other",
				ErrInvalid, where, j)
		case len(ov.Map.Overlays) > 0:
			return fmt.Errorf("%w: %s %d has overlays of its own — list them all on the map",
				ErrInvalid, where, j)
		case ov.Map.Time != nil:
			return fmt.Errorf("%w: %s %d plays through time, and an overlay is drawn over "+
				"the map as it is — give it a block of its own", ErrInvalid, where, j)
		}
		if err := ov.validateMap(where, j); err != nil {
			return err
		}
	}
	return nil
}

// validateMapSeries checks that colouring points by category leaves colour
// with one meaning.
//
// A choropleth shades by value, and so does a line, a hexagon and a heat
// field. Categorical dots on top of one would give the same channel two
// jobs — which was the whole reason maps refused `series` until now — so it
// is still refused there, and allowed where colour is otherwise unspent.
func (b Block) validateMapSeries(output string, i int) error {
	if b.Series.Field == "" {
		return nil
	}
	for _, l := range b.Map.Resolved() {
		if l.Coloured() {
			return fmt.Errorf("%w: %s map %d colours by %q and draws a %s layer, which "+
				"already spends colour on the value — colour scatter, bubble, cluster "+
				"or flow layers by category, and split the rest into another block",
				ErrInvalid, output, i, b.Series.Field, l)
		}
	}
	if b.Series.Grain != "" {
		return fmt.Errorf("%w: %s map %d sets a grain on series, which names a "+
			"category to colour by rather than a date to bucket", ErrInvalid, output, i)
	}
	return nil
}

// validateFold refuses the one aggregate that cannot survive being applied
// twice — see Block.Folds.
//
// Only the aggregate written on the block is visible here; one inherited from
// the field's own default is resolved where the datasets are, so query re-runs
// this check with both in hand. Catching it at authoring time is still worth
// the duplication: the author who typed `avg` is the one who can pick.
func (b Block) validateFold(output string, i int) error {
	if !b.Folds() {
		return nil
	}
	for _, m := range b.FoldedMeasures() {
		if Foldable(m.Aggregate) == Unfoldable {
			return fmt.Errorf("%w: %s map %d %s — which an average cannot survive. "+
				"Use sum, count, min or max, or split the layers across two blocks",
				ErrInvalid, output, i, b.FoldReason())
		}
	}
	return nil
}

// FoldReason says why a block's measure is applied twice, for the sentence
// refusing an aggregate that cannot be.
func (b Block) FoldReason() string {
	if b.Grouped() {
		return "draws the geometry field and points, so it runs per point and " +
			"adds each region up from those"
	}
	if b.Map != nil && b.foldsH3() {
		return "draws H3 cells, and adds each one up from the places or finer cells inside it"
	}
	if b.Map != nil && b.Map.Time != nil {
		return "plays through periods, and adds each place up across them for the map as it opens"
	}
	return "draws hexagons, and adds each one up from the points inside it"
}

// Fold is how a polygon's value is recomputed from the point rows under it.
type Fold string

const (
	// Unfoldable means the aggregate gives a different answer applied twice.
	Unfoldable Fold = ""
	FoldSum    Fold = "sum"
	FoldMin    Fold = "min"
	FoldMax    Fold = "max"
)

// Foldable maps an aggregate to the function that re-folds its partial
// results. A sum of sums is a sum and a count of counts is a sum; a min of
// mins is a min; an average of averages is a number nobody measured.
func Foldable(aggregate string) Fold {
	switch aggregate {
	case "sum", "count", "":
		// Empty is the field's default, which is resolved elsewhere. Treating
		// it as foldable here keeps this check to the case an author can fix.
		return FoldSum
	case "min":
		return FoldMin
	case "max":
		return FoldMax
	}
	return Unfoldable
}
