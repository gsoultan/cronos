// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// stepped turns a line's points into steps for paper.

package run

// stepped is a line through pts drawn as steps, as the screen draws one: level
// from each point to the next one's x, then straight up or down to it. A
// value that holds between changes — a price, a rate, a headcount — reads as
// held rather than as drifting.
func stepped(pts [][2]float64) [][2]float64 {
	if len(pts) < 2 {
		return pts
	}
	out := make([][2]float64, 0, 2*len(pts)-1)
	out = append(out, pts[0])
	for i := 1; i < len(pts); i++ {
		out = append(out, [2]float64{pts[i][0], pts[i-1][1]}, pts[i])
	}
	return out
}
