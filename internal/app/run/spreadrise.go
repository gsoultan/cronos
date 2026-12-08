// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Rise is one rise of a cumulative share's line: a ranked group of a
// category's rows.

package run

// Rise is one rise of a cumulative share's line: a ranked group of a
// category's rows, from its least value to its greatest, and the share of the
// category's rows at or below its greatest, 0 to 1. A group of one row is a
// step straight up at its value; a group of many — a hundredth of a large
// category — rises across the values it spans.
type Rise struct {
	From  float64 `json:"from"`
	To    float64 `json:"to"`
	Share float64 `json:"share"`
}

// rises are the category's groups as a cumulative share draws them.
func (s spreadRows) rises() []Rise {
	total := 0
	for _, g := range s.groups {
		total += g.rows
	}
	out := make([]Rise, len(s.groups))
	seen := 0
	for i, g := range s.groups {
		seen += g.rows
		out[i] = Rise{From: g.lo, To: g.hi, Share: float64(seen) / float64(max(total, 1))}
	}
	return out
}
