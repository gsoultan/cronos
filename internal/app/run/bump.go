// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// rank places each series of a bump chart in each bucket.

package run

import (
	"cmp"
	"slices"
)

// rank gives each group its place in each bucket, from one for the largest.
// A tie keeps the order the groups came in, which is the order they sort, so
// two equal series do not swap places from one bucket to the next.
func rank(groups []Group) {
	if len(groups) == 0 {
		return
	}
	order := make([]int, len(groups))
	for i := range groups {
		groups[i].Ranks = make([]int, len(groups[i].Bars))
	}
	for b := range groups[0].Bars {
		for i := range order {
			order[i] = i
		}
		slices.SortStableFunc(order, func(x, y int) int {
			return cmp.Compare(groups[y].Bars[b].Value, groups[x].Bars[b].Value)
		})
		for place, g := range order {
			groups[g].Ranks[b] = place + 1
		}
	}
}
