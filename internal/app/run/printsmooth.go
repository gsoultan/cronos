// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// curved turns a line's points into a monotone curve for paper.

package run

import "math"

// smoothSamples is how many straight pieces stand for each curved one on
// paper: past about eight, no printed line shows the corners.
const smoothSamples = 8

/*
curved is a line through pts drawn as the screen draws a smoothed one: a
monotone cubic (Fritsch–Carlson), sampled into short straight pieces, since a
printed mark is a polyline. Monotone, so between two points the curve stays
between their values — it never shows a peak or a dip that no row has.
*/
func curved(pts [][2]float64) [][2]float64 {
	n := len(pts)
	if n < 3 {
		return pts
	}
	m := monotoneTangents(pts)
	out := make([][2]float64, 0, (n-1)*smoothSamples+1)
	for i := 0; i < n-1; i++ {
		a, b := pts[i], pts[i+1]
		h := b[0] - a[0]
		for k := 0; k < smoothSamples; k++ {
			t := float64(k) / smoothSamples
			t2, t3 := t*t, t*t*t
			y := (2*t3-3*t2+1)*a[1] + (t3-2*t2+t)*h*m[i] + (-2*t3+3*t2)*b[1] + (t3-t2)*h*m[i+1]
			out = append(out, [2]float64{a[0] + t*h, y})
		}
	}
	return append(out, pts[n-1])
}

// monotoneTangents is the slope at each point that keeps a cubic through them
// from overshooting: zero at a peak or a trough, and each slope cut back where
// it would carry the curve past a neighbour.
func monotoneTangents(pts [][2]float64) []float64 {
	n := len(pts)
	d := make([]float64, n-1)
	for i := range d {
		if h := pts[i+1][0] - pts[i][0]; h != 0 {
			d[i] = (pts[i+1][1] - pts[i][1]) / h
		}
	}
	m := make([]float64, n)
	m[0], m[n-1] = d[0], d[n-2]
	for i := 1; i < n-1; i++ {
		if d[i-1]*d[i] > 0 {
			m[i] = (d[i-1] + d[i]) / 2
		}
	}
	for i := range d {
		if d[i] == 0 {
			m[i], m[i+1] = 0, 0
			continue
		}
		a, b := m[i]/d[i], m[i+1]/d[i]
		if s := a*a + b*b; s > 9 {
			t := 3 / math.Sqrt(s)
			m[i], m[i+1] = t*a*d[i], t*b*d[i]
		}
	}
	return m
}
