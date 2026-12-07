// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// slope keeps a slope chart's first period and its last.

package run

// slope keeps each series' first bucket and its last, which is all a slope
// chart compares: the periods between are a line chart's. A series read in
// one bucket only keeps it, and is drawn as nothing to compare.
func (b *Block) slope() {
	for i := range b.Groups {
		bars := b.Groups[i].Bars
		if len(bars) > 2 {
			b.Groups[i].Bars = []Bar{bars[0], bars[len(bars)-1]}
		}
	}
}
