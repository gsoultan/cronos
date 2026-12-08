// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Smooths each category's quantile groups into a density curve.

package run

import "math"

// curveSteps is how many points along the scale a density curve is read at:
// enough that a curve drawn through them is smooth at a dashboard's width,
// few enough that a category costs a short list.
const curveSteps = 48

// curves draws each category's density along the scale: a kernel density
// estimate over its quantile groups, each group a weight of its rows at its
// mean, the bandwidth Silverman's rule of thumb. Each curve encloses the same
// area, and all of them are scaled together so the tallest point of any is
// one: shapes compared side by side, not counts — a category of nine rows
// and one of nine thousand both fill their room.
//
// The groups stand in for the rows. A hundred of them place a shape well
// enough, but a bandwidth for four million rows is narrower than the gaps
// between a hundred means, and a curve through it is a comb. So the rule is
// given at most a hundred points, which is how many it actually has.
func curves(spreads []spreadRows, a Axis) [][]float64 {
	out := make([][]float64, len(spreads))
	tallest := 0.0
	for i, s := range spreads {
		out[i] = density(s, a)
		for _, v := range out[i] {
			tallest = math.Max(tallest, v)
		}
	}
	for _, c := range out {
		for k, v := range c {
			if tallest > 0 {
				v /= tallest
			}
			c[k] = math.Round(v*1000) / 1000
		}
	}
	return out
}

// density is one category's estimate at curveSteps points from a.Min to
// a.Max, in rows per unit of the number divided by its rows.
func density(s spreadRows, a Axis) []float64 {
	out := make([]float64, curveSteps)
	n, h := bandwidth(s, a)
	if n == 0 {
		return out
	}
	for k := range out {
		at := a.Min + (a.Max-a.Min)*float64(k)/float64(curveSteps-1)
		sum := 0.0
		for _, g := range s.groups {
			z := (at - g.mean) / h
			if z > -5 && z < 5 {
				sum += float64(g.rows) * math.Exp(-z*z/2)
			}
		}
		out[k] = sum / (float64(n) * h * math.Sqrt(2*math.Pi))
	}
	return out
}

// bandwidth is a category's row count and its kernel's width: 0.9 times the
// lesser of its standard deviation and its interquartile range over 1.34,
// times its count to the minus fifth — the count no more than its groups'.
// Every row at one value has no spread to scale by, so it takes a sixtieth
// of the scale: a spike, which is what it is.
func bandwidth(s spreadRows, a Axis) (int, float64) {
	n, sum, sq := 0, 0.0, 0.0
	for _, g := range s.groups {
		n += g.rows
		sum += float64(g.rows) * g.mean
	}
	if n == 0 {
		return 0, 1
	}
	mean := sum / float64(n)
	for _, g := range s.groups {
		sq += float64(g.rows) * (g.mean - mean) * (g.mean - mean)
	}
	sd := math.Sqrt(sq / float64(n))
	if iqr := (s.atShare(n, 0.75) - s.atShare(n, 0.25)) / 1.34; iqr > 0 {
		sd = math.Min(sd, iqr)
	}
	floor := (a.Max - a.Min) / 60
	h := 0.9 * sd * math.Pow(float64(min(n, len(s.groups))), -0.2)
	return n, math.Max(h, floor)
}
