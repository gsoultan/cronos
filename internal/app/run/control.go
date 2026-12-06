// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A control chart's average, limits and the points beyond them.

package run

import (
	"math"
	"slices"
	"strconv"
)

// Limits are where a control chart's process is expected to stay: its
// average, and a band a few standard deviations either side. Lower is absent
// where it would fall below nothing and nothing drawn does, as for a count or
// a duration: a limit no point can cross flags nothing and costs a line.
type Limits struct {
	Sigma float64  `json:"sigma"`
	Mean  float64  `json:"mean"`
	Upper float64  `json:"upper"`
	Lower *float64 `json:"lower,omitempty"`
}

// control works out a control chart's limits from the points it drew, names
// them as reference lines, marks the points beyond them, and scales the chart
// over the points and the limits rather than from nothing: a process is read
// against its own band, and a scale from zero squeezes it into a sliver.
//
// The deviation is the population's, of the points on show. Fewer than two
// points have none, and the chart is drawn as a plain line.
func (b *Block) control(sigma float64) {
	values := make([]float64, len(b.Series))
	for i, s := range b.Series {
		values[i] = s.Value
	}
	if len(values) < 2 {
		return
	}
	mean, sd := meanDev(values)
	l := Limits{Sigma: sigma, Mean: mean, Upper: mean + sigma*sd}
	low, floor := mean-sigma*sd, 0.0
	if low >= 0 || slices.Min(values) < 0 {
		l.Lower, floor = &low, low
	}
	b.Limits = &l
	tag := " (" + strconv.FormatFloat(sigma, 'f', -1, 64) + "σ)"
	if sigma == 3 {
		tag = ""
	}
	b.References = append(b.References,
		RefLine{Label: "Upper limit" + tag, Value: l.Upper, Formatted: compact(l.Upper)},
		RefLine{Label: "Average", Value: mean, Formatted: compact(mean)})
	if l.Lower != nil {
		b.References = append(b.References, RefLine{Label: "Lower limit" + tag, Value: low, Formatted: compact(low)})
	}
	b.Outside = []int{}
	for i, v := range values {
		if v > l.Upper || (l.Lower != nil && v < low) {
			b.Outside = append(b.Outside, i)
		}
	}
	y := spanAxis(append(values, l.Upper, floor))
	b.YAxis = &y
}

// meanDev is the values' average and their population standard deviation.
func meanDev(values []float64) (mean, sd float64) {
	for _, v := range values {
		mean += v
	}
	mean /= float64(len(values))
	for _, v := range values {
		sd += (v - mean) * (v - mean)
	}
	return mean, math.Sqrt(sd / float64(len(values)))
}
