// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A marimekko's columns: each category's share of the whole, split by series.

package run

import (
	"slices"

	"github.com/gsoultan/cronos/internal/core/definition"
)

// Segment is one category of a marimekko: as wide as its share of the whole,
// From and To across the chart, and its parts stacked within it.
type Segment struct {
	Label     string        `json:"label"`
	Value     float64       `json:"value"`
	Formatted string        `json:"formatted"`
	Share     float64       `json:"share"`
	Said      string        `json:"said"`
	From      float64       `json:"from"`
	To        float64       `json:"to"`
	Parts     []SegmentPart `json:"parts"`
}

// SegmentPart is one series within a marimekko's column: its value, its share of
// the column, and where it runs, From and To down the column from the top.
type SegmentPart struct {
	Label     string  `json:"label"`
	Slot      int     `json:"slot"`
	Value     float64 `json:"value"`
	Formatted string  `json:"formatted"`
	Share     float64 `json:"share"`
	Said      string  `json:"said"`
	From      float64 `json:"from"`
	To        float64 `json:"to"`
}

// readMekko reads a marimekko: the grid of series by category a split chart
// reads, laid out as columns as wide as each category's share of the whole
// and parts as tall as each series' share of its column.
//
// Only what is above nothing is drawn: a share is a part of a whole, and a
// negative value has no width to take. The widest column comes first unless
// the author sorted them, because a market map is read biggest segment first.
func readMekko(blk definition.Block, rows Rows) ([]Segment, error) {
	groups, err := readGroups(rows, blk.X.Grain)
	if err != nil || len(groups) == 0 {
		return []Segment{}, err
	}
	buckets := len(groups[0].Bars)
	out := make([]Segment, buckets)
	var whole float64
	for i := range out {
		col := Segment{Label: groups[0].Bars[i].Label, Parts: make([]SegmentPart, 0, len(groups))}
		for _, g := range groups {
			bar := g.Bars[i]
			col.Parts = append(col.Parts, SegmentPart{Label: g.Label, Slot: g.Slot,
				Value: bar.Value, Formatted: bar.Formatted})
			col.Value += max(bar.Value, 0)
		}
		col.Formatted = compact(col.Value)
		whole += col.Value
		out[i] = col
	}
	if len(blk.Sort) == 0 {
		slices.SortStableFunc(out, func(a, b Segment) int {
			switch {
			case a.Value > b.Value:
				return -1
			case a.Value < b.Value:
				return 1
			}
			return 0
		})
	}
	var across float64
	for i := range out {
		c := &out[i]
		if whole > 0 {
			c.Share = c.Value / whole
		}
		c.Said, c.From = percentOf(c.Share), across
		across += c.Share
		c.To = across
		var down float64
		for j := range c.Parts {
			p := &c.Parts[j]
			if c.Value > 0 {
				p.Share = max(p.Value, 0) / c.Value
			}
			p.Said, p.From = percentOf(p.Share), down
			down += p.Share
			p.To = down
		}
	}
	return out, nil
}

// writeMekko writes a marimekko's segments and parts in the measure's format;
// their shares are already percentages.
func (b *Block) writeMekko(nf numberFormat) {
	if nf.plain() {
		return
	}
	for i := range b.Segments {
		c := &b.Segments[i]
		c.Formatted = nf.short(c.Value)
		for j := range c.Parts {
			c.Parts[j].Formatted = nf.short(c.Parts[j].Value)
		}
	}
}
