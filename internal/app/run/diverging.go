// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Divergence is a diverging chart's row, laid out either side of a middle line.

package run

import (
	"math"
	"slices"

	"github.com/gsoultan/cronos/internal/core/definition"
)

// Divergence is a diverging chart's row: a category of x and its parts, one
// a level, each placed as a share of the row's whole on a scale through
// nothing — the negative levels left of it, the positive right.
type Divergence struct {
	Label string    `json:"label"`
	Parts []DivPart `json:"parts"`
}

// DivPart is one level of a row: its value, its share of the row, and where
// it runs from and to on the share scale, a fraction either side of nothing.
type DivPart struct {
	Value     float64 `json:"value"`
	Formatted string  `json:"formatted"`
	Share     float64 `json:"share"`
	Said      string  `json:"said"`
	From      float64 `json:"from"`
	To        float64 `json:"to"`
}

// Level is a diverging chart's level, in order, with the tone it is drawn in.
type Level struct {
	Label string `json:"label"`
	Tone  string `json:"tone"`
}

// readDiverging reads (bucket, level, value) as a grouped chart does, puts
// the levels in the order the block lists them, and lays each row out from
// the middle.
func readDiverging(blk definition.Block, rows Rows) ([]Divergence, []Level, *Axis, error) {
	groups, err := readGroups(rows, blk.X.Grain)
	if err != nil {
		return nil, nil, nil, err
	}
	groups = inLevels(groups, blk.Levels)
	levels := make([]Level, len(groups))
	for i, g := range groups {
		levels[i] = Level{Label: g.Label, Tone: levelTone(i, len(groups))}
	}
	out := []Divergence{}
	left, right := 0.0, 0.0
	if len(groups) > 0 {
		for i, bucket := range groups[0].Bars {
			row := divergence(groups, i)
			row.Label = bucket.Label
			for _, p := range row.Parts {
				left, right = math.Max(left, -p.From), math.Max(right, p.To)
			}
			out = append(out, row)
		}
	}
	x := shareSpan(left, right)
	return out, levels, &x, nil
}

// inLevels orders the groups as listed, the ones the list leaves out after
// it in the order they came.
func inLevels(groups []Group, levels []string) []Group {
	if len(levels) == 0 {
		return groups
	}
	rank := func(g Group) int {
		if i := slices.Index(levels, g.Label); i >= 0 {
			return i
		}
		return len(levels)
	}
	slices.SortStableFunc(groups, func(a, b Group) int { return rank(a) - rank(b) })
	return groups
}

// divergence lays out bucket i: a middle level astride nothing, the levels
// before it outward to the left from there and the levels after it outward
// to the right, each as its share of the row's whole.
func divergence(groups []Group, i int) Divergence {
	n := len(groups)
	whole := 0.0
	for _, g := range groups {
		whole += math.Max(g.Bars[i].Value, 0)
	}
	parts := make([]DivPart, n)
	for j, g := range groups {
		v := math.Max(g.Bars[i].Value, 0)
		share := 0.0
		if whole > 0 {
			share = v / whole
		}
		parts[j] = DivPart{Value: g.Bars[i].Value, Formatted: g.Bars[i].Formatted, Share: share, Said: percentOf(share)}
	}
	half := n / 2
	left, right := 0.0, 0.0
	if n%2 == 1 {
		mid := &parts[half]
		mid.From, mid.To = -mid.Share/2, mid.Share/2
		left, right = mid.From, mid.To
	}
	for j := half - 1; j >= 0; j-- {
		parts[j].To, parts[j].From = left, left-parts[j].Share
		left = parts[j].From
	}
	for j := n - half; j < n; j++ {
		parts[j].From, parts[j].To = right, right+parts[j].Share
		right = parts[j].To
	}
	return Divergence{Parts: parts}
}

// levelTone is level i of n's colour: the diverging ramp's orange for the
// negative half, darkest furthest out, its blue for the positive half the
// same way, and grey for a middle level.
func levelTone(i, n int) string {
	half := n / 2
	if n%2 == 1 && i == half {
		return "neutral"
	}
	ramp := map[int][]string{1: {"div-5"}, 2: {"div-6", "div-4"}, 3: {"div-6", "div-5", "div-4"}}
	side := ramp[min(half, 3)]
	if i < half {
		return side[min(len(side)-1, max(0, i-(half-len(side))))]
	}
	k := n - 1 - i // from the outer end of the positive half
	tones := map[string]string{"div-6": "div-1", "div-5": "div-2", "div-4": "div-3"}
	return tones[side[min(len(side)-1, max(0, k-(half-len(side))))]]
}

// shareSpan is a share scale from as far left as a row reaches to as far
// right, on round tenths through nothing — a fifth past a half, so the ticks
// stay few — its ticks said as shares without a sign: 40% left reads as 40%.
func shareSpan(left, right float64) Axis {
	step := 0.1
	if left+right > 0.6 {
		step = 0.2
	}
	lo := -math.Max(step, math.Ceil(left/step-1e-9)*step)
	hi := math.Max(step, math.Ceil(right/step-1e-9)*step)
	out := Axis{Min: lo, Max: hi}
	for v := lo; v <= hi+step/2; v += step {
		out.Ticks = append(out.Ticks, Tick{At: (v - lo) / (hi - lo), Label: percent(math.Abs(v))})
	}
	return out
}

// writeDiverging writes each part's value in the measure's format; the
// shares are shares, written when they were read.
func (b *Block) writeDiverging(nf numberFormat) {
	if nf.plain() {
		return
	}
	for i := range b.Divergences {
		for j := range b.Divergences[i].Parts {
			p := &b.Divergences[i].Parts[j]
			p.Formatted = nf.short(p.Value)
		}
	}
}
