// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Spread is one category's rows as a chart drawn from quantiles reads them.

package run

// Spread is one category's rows as a chart drawn from quantiles reads them:
// how many there are, the quartiles and median, and whichever shape its chart
// draws — a density's curve or a violin's, read at even steps along the
// number's scale.
//
// The quartiles are the nearest rank's, as a box plot's are, to within a
// hundredth of the rows: the category is read in a hundred ranked groups
// rather than row by row, so for more than a hundred rows a quartile is
// placed between the least and greatest of the group its rank falls in.
type Spread struct {
	Label  string  `json:"label"`
	N      int     `json:"n"`
	Q1     float64 `json:"q1"`
	Median float64 `json:"median"`
	Q3     float64 `json:"q3"`
	// Said is the three as the engine formats them: quartile, median,
	// quartile.
	Said [3]string `json:"said"`
	// Curve is how thickly the rows lie at each of curveSteps points evenly
	// along the number's scale, from its Min to its Max, as a share of the
	// thickest any category reaches — so the categories' curves are drawn
	// to one height and compared by shape, each enclosing the same area.
	Curve []float64 `json:"curve,omitempty"`
	// Dots are a beeswarm's, low to high: each ranked group at its mean.
	Dots []Dot `json:"dots,omitempty"`
	// Rises are a cumulative share's, low to high: each ranked group's
	// least and greatest value and the share of the rows at or below it.
	Rises []Rise `json:"rises,omitempty"`
}
