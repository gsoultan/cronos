// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A waffle's squares: each category's share of a hundred.

package run

import (
	"math"
	"slices"
)

// WaffleSquares is how many squares a waffle draws: ten by ten, one a percent.
const WaffleSquares = 100

// Square is one category of a waffle: its value, its share of the whole, and
// how many of the hundred squares it fills.
type Square struct {
	Label     string  `json:"label"`
	Slot      int     `json:"slot"`
	Value     float64 `json:"value"`
	Formatted string  `json:"formatted"`
	Share     float64 `json:"share"`
	Said      string  `json:"said"`
	Count     int     `json:"count"`
}

// waffle shares the hundred squares out among the series by the largest
// remainder, so the counts add up to a hundred however the shares round: 33.4,
// 33.3 and 33.3 fill 34, 33 and 33, where rounding each fills 99. Only what is
// above nothing takes squares; the largest share comes first, so the grid
// fills from its biggest part.
func (b *Block) waffle() {
	var whole float64
	for _, s := range b.Series {
		whole += max(s.Value, 0)
	}
	out := make([]Square, len(b.Series))
	type rest struct {
		i    int
		frac float64
	}
	var rests []rest
	given := 0
	for i, s := range b.Series {
		sq := Square{Label: s.Label, Slot: i, Value: s.Value, Formatted: s.Formatted}
		if whole > 0 {
			sq.Share = max(s.Value, 0) / whole
		}
		exact := sq.Share * WaffleSquares
		sq.Count = int(math.Floor(exact))
		sq.Said = percentOf(sq.Share)
		given += sq.Count
		rests = append(rests, rest{i, exact - float64(sq.Count)})
		out[i] = sq
	}
	slices.SortStableFunc(rests, func(a, b rest) int {
		switch {
		case a.frac > b.frac:
			return -1
		case a.frac < b.frac:
			return 1
		}
		return 0
	})
	for k := 0; whole > 0 && given < WaffleSquares && k < len(rests); k++ {
		out[rests[k].i].Count++
		given++
	}
	slices.SortStableFunc(out, func(a, b Square) int {
		switch {
		case a.Share > b.Share:
			return -1
		case a.Share < b.Share:
			return 1
		}
		return 0
	})
	b.Squares = out
}
