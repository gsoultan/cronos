// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A tree chart's nodes: each category joined to its parent, laid out left to right.

package run

import "github.com/gsoultan/cronos/internal/core/definition"

// MaxTreeNodes is the most boxes a tree draws. Past it, a tree is a list
// someone has to scroll sideways through, and a table reads it better.
const MaxTreeNodes = 200

// Tree is a tree chart's layout: its nodes, how many levels deep it runs and
// how many rows its leaves take.
type Tree struct {
	Nodes  []TreeNode `json:"nodes"`
	Levels int        `json:"levels"`
	Rows   int        `json:"rows"`
}

// TreeNode is one box of a tree: its own measure and its branch's — itself
// and everything under it — its level from the left, from 0, and its row from
// the top, a leaf on a whole row and a parent midway between its first and
// last child. Parent is empty for a root.
type TreeNode struct {
	Label     string  `json:"label"`
	Parent    string  `json:"parent,omitempty"`
	Level     int     `json:"level"`
	Row       float64 `json:"row"`
	Value     float64 `json:"value"`
	Formatted string  `json:"formatted"`
	Total     float64 `json:"total"`
	TotalSaid string  `json:"totalSaid"`
	Leaf      bool    `json:"leaf,omitempty"`
}

// readTree reads a tree: a row per category of x with the category series
// names as its parent, and the measure.
//
// A node whose parent is blank, or names nothing on the chart, is a root, so
// a filter that drops a manager leaves their team as a tree of its own rather
// than dropping it. A loop — two nodes each other's parent — would have no
// root at all, so a node met again on its own way up is made one. Children
// keep the order the rows came in, which is the author's sort.
func readTree(blk definition.Block, rows Rows) (*Tree, error) {
	type node struct {
		label, parent string
		value         float64
	}
	var nodes []node
	at := map[string]int{}
	for rows.Next() {
		var rawX, rawParent, rawValue any
		if err := rows.Scan(&rawX, &rawParent, &rawValue); err != nil {
			return nil, err
		}
		label := bucketLabel(rawX, blk.X.Grain)
		parent := ""
		if rawParent != nil {
			parent = cell(rawParent)
		}
		v, _ := number(rawValue)
		if i, seen := at[label]; seen {
			nodes[i].value += v
			if nodes[i].parent == "" {
				nodes[i].parent = parent
			}
			continue
		}
		if len(nodes) == MaxTreeNodes {
			continue
		}
		at[label] = len(nodes)
		nodes = append(nodes, node{label: label, parent: parent, value: v})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Roots: a blank parent, one not on the chart, itself, or a loop.
	parentOf := make([]int, len(nodes))
	for i, n := range nodes {
		p, ok := at[n.parent]
		if !ok || n.parent == "" || p == i {
			p = -1
		}
		parentOf[i] = p
	}
	for i := range nodes {
		seen := map[int]bool{i: true}
		for p := parentOf[i]; p >= 0; p = parentOf[p] {
			if seen[p] {
				parentOf[p] = -1
				break
			}
			seen[p] = true
		}
	}
	children := make([][]int, len(nodes))
	var roots []int
	for i, p := range parentOf {
		if p < 0 {
			roots = append(roots, i)
		} else {
			children[p] = append(children[p], i)
		}
	}

	out := &Tree{Nodes: make([]TreeNode, 0, len(nodes))}
	// Depth first, so a branch's boxes sit together and a parent is laid out
	// once its children have their rows.
	var place func(i, level int) (float64, float64)
	place = func(i, level int) (row, total float64) {
		n := TreeNode{Label: nodes[i].label, Level: level, Value: nodes[i].value,
			Formatted: compact(nodes[i].value), Total: nodes[i].value}
		if p := parentOf[i]; p >= 0 {
			n.Parent = nodes[p].label
		}
		k := len(out.Nodes)
		out.Nodes = append(out.Nodes, n)
		out.Levels = max(out.Levels, level+1)
		if len(children[i]) == 0 {
			row = float64(out.Rows)
			out.Rows++
			out.Nodes[k].Leaf = true
		} else {
			first, last := -1.0, 0.0
			for _, c := range children[i] {
				r, t := place(c, level+1)
				if first < 0 {
					first = r
				}
				last = r
				out.Nodes[k].Total += t
			}
			row = (first + last) / 2
		}
		out.Nodes[k].Row = row
		out.Nodes[k].TotalSaid = compact(out.Nodes[k].Total)
		return row, out.Nodes[k].Total
	}
	for _, r := range roots {
		place(r, 0)
	}
	return out, nil
}

// writeAs writes a tree's figures in the measure's format.
func (t *Tree) writeAs(nf numberFormat) {
	if t == nil || nf.plain() {
		return
	}
	for i := range t.Nodes {
		n := &t.Nodes[i]
		n.Formatted, n.TotalSaid = nf.short(n.Value), nf.short(n.Total)
	}
}
