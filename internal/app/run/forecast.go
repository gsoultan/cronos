// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A line chart's straight-line trend, and its forecast past the last period.

package run

import (
	"fmt"
	"math"
	"slices"
	"time"
)

// Forecast is a line's least-squares trend: Fit along the buckets drawn, one
// a bucket, and Ahead past the last of them, each with the range the value is
// likely to fall in.
type Forecast struct {
	Fit   []Bar   `json:"fit"`
	Ahead []Ahead `json:"ahead"`
}

// Ahead is one period past the data: the trend's value there, and the low and
// high of its likely range.
type Ahead struct {
	Label     string  `json:"label"`
	Value     float64 `json:"value"`
	Formatted string  `json:"formatted"`
	Low       float64 `json:"low"`
	High      float64 `json:"high"`
	LowSaid   string  `json:"lowSaid"`
	HighSaid  string  `json:"highSaid"`
}

// forecast fits a straight line through the series by least squares, the
// buckets one step apart, and runs it periods past the last bucket.
//
// The likely range is the 95% prediction interval: Student's t on the
// residuals' deviation, widening with distance from the data's middle, so a
// forecast three months out says how much less it knows than one month out.
// Fewer than three points leave nothing to measure the scatter by, and draw
// a plain line. A range that would dip below nothing is cut at it where
// nothing drawn is below it, as for revenue or a count.
func (b *Block) forecast(periods int, grain string) {
	n := len(b.Series)
	if n < 3 || periods <= 0 {
		return
	}
	labels := nextBuckets(b.Series[n-1].Label, grain, periods)
	if len(labels) == 0 {
		return
	}
	ys := make([]float64, n)
	for i, s := range b.Series {
		ys[i] = s.Value
	}
	slope, at0, scatter, sxx, mid := leastSquares(ys)
	t := tQuantile(n - 2)
	floor := slices.Min(ys) >= 0

	f := &Forecast{Fit: make([]Bar, n), Ahead: make([]Ahead, len(labels))}
	reach := append([]float64(nil), ys...)
	for i := range n {
		v := at0 + slope*float64(i)
		f.Fit[i] = Bar{Label: b.Series[i].Label, Value: v, Formatted: compact(v)}
		reach = append(reach, v)
	}
	for k, label := range labels {
		x := float64(n + k)
		v := at0 + slope*x
		spread := t * scatter * math.Sqrt(1+1/float64(n)+(x-mid)*(x-mid)/sxx)
		lo, hi := v-spread, v+spread
		if floor {
			lo, v = math.Max(lo, 0), math.Max(v, 0)
		}
		f.Ahead[k] = Ahead{Label: label, Value: v, Formatted: compact(v),
			Low: lo, High: hi, LowSaid: compact(lo), HighSaid: compact(hi)}
		reach = append(reach, v, lo, hi)
	}
	b.Forecast = f
	y := axis(reach)
	b.YAxis = &y
}

// leastSquares fits y = at0 + slope·i through ys at i = 0, 1, 2…, and says
// how far the points scatter about it, the spread of i about its middle, and
// that middle.
func leastSquares(ys []float64) (slope, at0, scatter, sxx, mid float64) {
	n := float64(len(ys))
	mid = (n - 1) / 2
	var mean, sxy float64
	for _, y := range ys {
		mean += y
	}
	mean /= n
	for i, y := range ys {
		dx := float64(i) - mid
		sxx += dx * dx
		sxy += dx * (y - mean)
	}
	slope = sxy / sxx
	at0 = mean - slope*mid
	var sse float64
	for i, y := range ys {
		r := y - (at0 + slope*float64(i))
		sse += r * r
	}
	return slope, at0, math.Sqrt(sse / (n - 2)), sxx, mid
}

// tTable is Student's t at 97.5%, for 1 to 30 degrees of freedom: the half of
// a 95% interval either side.
var tTable = []float64{12.706, 4.303, 3.182, 2.776, 2.571, 2.447, 2.365, 2.306, 2.262, 2.228,
	2.201, 2.179, 2.160, 2.145, 2.131, 2.120, 2.110, 2.101, 2.093, 2.086,
	2.080, 2.074, 2.069, 2.064, 2.060, 2.056, 2.052, 2.048, 2.045, 2.042}

func tQuantile(df int) float64 {
	if df >= 1 && df <= len(tTable) {
		return tTable[df-1]
	}
	return 1.96
}

// nextBuckets names the periods after last, a bucket of grain: the labels
// the database would have given them. Nothing where last does not read back
// as a bucket of grain.
func nextBuckets(last, grain string, periods int) []string {
	var at time.Time
	switch grain {
	case "quarter":
		var q, y int
		if _, err := fmt.Sscanf(last, "Q%d %d", &q, &y); err != nil || q < 1 || q > 4 {
			return nil
		}
		at = time.Date(y, time.Month(3*(q-1)+1), 1, 0, 0, 0, 0, time.UTC)
	default:
		layout, ok := bucketLayouts[grain]
		if !ok {
			return nil
		}
		var err error
		if at, err = time.Parse(layout, last); err != nil {
			return nil
		}
	}
	out := make([]string, periods)
	for k := range out {
		switch grain {
		case "year":
			at = at.AddDate(1, 0, 0)
		case "quarter":
			at = at.AddDate(0, 3, 0)
		default:
			at = at.AddDate(0, 1, 0)
		}
		out[k] = bucketLabel(at, grain)
	}
	return out
}
