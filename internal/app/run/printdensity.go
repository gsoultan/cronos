// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printDensity draws a density chart's curves for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printDensity draws a density chart as the screen does: each category's
// curve along the number's scale, washed underneath in its colour and drawn
// firm along its top, a dashed rule up to it at its median, the first
// category in front — and a key where there is more than one. A ridgeline
// draws each in a row of its own, first at the top, named down the left.
func printDensity(c *document.Chart, b Block) {
	if len(b.Spreads) == 0 || b.XAxis == nil {
		return
	}
	ridges := b.Chart == "ridgeline"
	n := len(b.Spreads)
	// A ridgeline's rows, first at the top, each curve nearly two rows tall.
	step := 1 / (float64(n) + 0.8)
	floor, tall := func(int) float64 { return 1 }, 0.94
	if ridges {
		floor = func(i int) float64 { return 1 - float64(n-1-i)*step }
		tall = 1.8 * step
		c.Height = rowsHeight(n, 9)
	}
	for j := range n {
		i := n - 1 - j
		if ridges {
			i = j
		}
		top := curvePoints(b.Spreads[i].Curve, floor(i)-tall, floor(i))
		if len(top) == 0 {
			continue
		}
		area := append([][2]float64{{0, floor(i)}}, smoothed(top)...)
		area = append(area, [2]float64{1, floor(i)})
		s := b.Spreads[i]
		at := norm(s.Median, b.XAxis.Min, b.XAxis.Max)
		median := stroke(0.6, tone(i), [2]float64{at, floor(i)}, [2]float64{at, floor(i) - tall*heightAt(s.Curve, at)})
		wash := tone(i) + "-wash"
		if ridges {
			// Firm enough to stand in front of the row behind it.
			wash = tone(i) + "-soft"
			c.Ticks = append(c.Ticks, document.Tick{At: 1 - floor(i), Label: s.Label})
		}
		median.Dash = true
		c.Marks = append(c.Marks,
			document.Mark{Kind: document.PolyMark, Tone: wash, Points: area},
			stroke(1.2, tone(i), smoothed(lifted(top, s.Curve))...), median)
	}
	c.Marks = append(c.Marks, stroke(0.6, "neutral", [2]float64{0, 1}, [2]float64{1, 1}))
	c.XTicks = ticksOf(b.XAxis)
	if len(b.Spreads) > 1 && !ridges {
		for i, s := range b.Spreads {
			c.Keys = append(c.Keys, document.Key{Tone: tone(i), Label: s.Label})
		}
	}
}

// curvePoints places a curve read at even steps across the box, its tallest
// point at top and nothing at base, both as shares of the box's height
// measured down.
func curvePoints(curve []float64, top, base float64) [][2]float64 {
	if len(curve) < 2 {
		return nil
	}
	out := make([][2]float64, len(curve))
	for k, v := range curve {
		out[k] = [2]float64{float64(k) / float64(len(curve)-1), base - (base-top)*v}
	}
	return out
}

// lifted is a curve's points from just before it leaves the floor to just
// after it returns: ruled along the floor too, the front category's line
// drew over every other one's tails.
func lifted(points [][2]float64, curve []float64) [][2]float64 {
	first, last := -1, -1
	for k, v := range curve {
		if v > 0.002 {
			if first < 0 {
				first = k
			}
			last = k
		}
	}
	if first < 0 {
		return points
	}
	return points[max(first-1, 0):min(last+2, len(points))]
}

// heightAt is a curve's height a share of the way along it, between the two
// steps either side.
func heightAt(curve []float64, share float64) float64 {
	if len(curve) == 0 {
		return 0
	}
	at := minOf(maxOf(share, 0), 1) * float64(len(curve)-1)
	k := int(at)
	if k >= len(curve)-1 {
		return curve[len(curve)-1]
	}
	return curve[k] + (curve[k+1]-curve[k])*(at-float64(k))
}

// smoothed is a line through points with four more between each pair, on a
// Catmull-Rom spline: the page draws straight segments, and a curve read at
// 48 steps shows its corners at a page's width.
func smoothed(points [][2]float64) [][2]float64 {
	if len(points) < 3 {
		return points
	}
	at := func(i int) [2]float64 { return points[max(0, min(i, len(points)-1))] }
	out := make([][2]float64, 0, len(points)*5)
	for i := 0; i < len(points)-1; i++ {
		p0, p1, p2, p3 := at(i-1), at(i), at(i+1), at(i+2)
		for k := range 5 {
			t := float64(k) / 5
			var q [2]float64
			for d := range 2 {
				q[d] = 0.5 * (2*p1[d] + (p2[d]-p0[d])*t + (2*p0[d]-5*p1[d]+4*p2[d]-p3[d])*t*t +
					(3*p1[d]-p0[d]-3*p2[d]+p3[d])*t*t*t)
			}
			out = append(out, q)
		}
	}
	return append(out, points[len(points)-1])
}
