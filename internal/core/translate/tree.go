// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Groups tokens by parentheses, so a rule can see a function's arguments and
// a subquery's own SELECT.

package translate

import (
	"fmt"
	"strings"
)

// node is a token, or a parenthesised group of nodes when kids is non-nil.
// A bare node is a sequence a rule built — a rewritten call, a CAST — written
// without parentheses of its own and treated as one operand by the rules that
// run after it. notes are the indexes of the Notes that belong to the line
// this node ends up on.
type node struct {
	tok   token
	kids  []*node
	bare  bool
	notes []int
	iv    *interval // set on an interval written on its own, for a call around it to read
}

func (n *node) group() bool { return n.kids != nil && !n.bare }

// tree nests tokens by parentheses.
func tree(toks []token) ([]*node, error) {
	root := &node{kids: []*node{}}
	stack := []*node{root}
	for _, t := range toks {
		top := stack[len(stack)-1]
		switch {
		case t.is("("):
			g := &node{tok: t, kids: []*node{}}
			top.kids = append(top.kids, g)
			stack = append(stack, g)
		case t.is(")"):
			if len(stack) == 1 {
				return nil, fmt.Errorf("%w: a ) has no (", ErrUnreadable)
			}
			stack = stack[:len(stack)-1]
		default:
			top.kids = append(top.kids, &node{tok: t})
		}
	}
	if len(stack) != 1 {
		return nil, fmt.Errorf("%w: a ( is never closed", ErrUnreadable)
	}
	return root.kids, nil
}

// text is a node list written out.
func text(ns []*node) string {
	var b strings.Builder
	write(&b, ns, nil)
	return b.String()
}

// write emits ns, recording in lines the output line each noted node lands on.
func write(b *strings.Builder, ns []*node, lines map[int]int) {
	for _, n := range ns {
		if lines != nil {
			for _, i := range n.notes {
				lines[i] = strings.Count(b.String(), "\n") + 1
			}
		}
		if n.kids != nil {
			if !n.bare {
				b.WriteByte('(')
			}
			write(b, n.kids, lines)
			if !n.bare {
				b.WriteByte(')')
			}
			continue
		}
		b.WriteString(n.tok.text)
	}
}

func rawNode(s string) *node { return &node{tok: token{kind: raw, text: s}} }

// solid reports whether n carries meaning, as against spacing and comments.
func solid(n *node) bool {
	return n.kids != nil || (n.tok.kind != space && n.tok.kind != comment)
}

// nextSolid is the index of the first meaningful node at or after i, or -1.
func nextSolid(ns []*node, i int) int {
	for ; i < len(ns); i++ {
		if solid(ns[i]) {
			return i
		}
	}
	return -1
}

// prevSolid is the index of the last meaningful node at or before i, or -1.
func prevSolid(ns []*node, i int) int {
	for ; i >= 0; i-- {
		if solid(ns[i]) {
			return i
		}
	}
	return -1
}

// args splits a group's children at its top-level commas, trimmed.
func args(g *node) [][]*node {
	var out [][]*node
	var cur []*node
	for _, k := range g.kids {
		if !k.group() && k.tok.is(",") {
			out = append(out, trim(cur))
			cur = nil
			continue
		}
		cur = append(cur, k)
	}
	if len(trim(cur)) > 0 || len(out) > 0 {
		out = append(out, trim(cur))
	}
	return out
}

func trim(ns []*node) []*node {
	for len(ns) > 0 && !solid(ns[0]) {
		ns = ns[1:]
	}
	for len(ns) > 0 && !solid(ns[len(ns)-1]) {
		ns = ns[:len(ns)-1]
	}
	return ns
}

// splice replaces ns[from:to] with what.
func splice(ns []*node, from, to int, what ...*node) []*node {
	out := make([]*node, 0, len(ns)-(to-from)+len(what))
	out = append(out, ns[:from]...)
	out = append(out, what...)
	return append(out, ns[to:]...)
}
