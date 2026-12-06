// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printHierarchy draws a tree chart's boxes and links for paper.

package run

import (
	"math"

	"github.com/gsoultan/cronos/internal/core/document"
)

// printHierarchy draws a tree as the screen does: a column a level from the left,
// a box a node on its row, named on its left and its branch's figure on its
// right, and an elbow from each parent's right edge to each child's left.
// A root's box is solid and the rest washed, so where each tree starts reads
// at a glance.
func printHierarchy(c *document.Chart, b Block) {
	t := b.Tree
	if t == nil || len(t.Nodes) == 0 || t.Rows == 0 {
		return
	}
	c.Height = rowsHeight(t.Rows, 7)
	// The links need only a gap between columns; the boxes take the rest.
	const link = 0.035
	w := (1 - link*float64(t.Levels-1)) / float64(t.Levels)
	col, slot := w+link, 1/float64(t.Rows)
	h := math.Min(slot*0.72, 0.2)
	box := func(n TreeNode) (x, y float64) { return float64(n.Level) * col, (n.Row + 0.5) * slot }
	where := map[string]TreeNode{}
	for _, n := range t.Nodes {
		where[n.Label] = n
	}
	for _, n := range t.Nodes {
		p, ok := where[n.Parent]
		if n.Parent == "" || !ok {
			continue
		}
		px, py := box(p)
		cx, cy := box(n)
		mid := px + w + (cx-px-w)/2
		c.Marks = append(c.Marks, document.Mark{Kind: document.LineMark, Tone: "line", Stroke: 0.8,
			Points: [][2]float64{{px + w, py}, {mid, py}, {mid, cy}, {cx, cy}}})
	}
	runes := int(w/charWidth) - 2
	for _, n := range t.Nodes {
		x, y := box(n)
		tone, ink := "series-1-wash", "ink"
		if n.Parent == "" {
			tone, ink = "series-1", "paper"
		}
		c.Marks = append(c.Marks,
			document.Mark{Kind: document.RectMark, X: x, Y: y - h/2, W: w, H: h, Tone: tone,
				Label: n.Label, Value: n.TotalSaid},
			text(x+0.006, y, cut(n.Label, max(runes-len([]rune(n.TotalSaid))-1, 4)), ink, "start", n.Parent == ""),
			text(x+w-0.006, y, n.TotalSaid, ink, "end", false))
	}
}
