// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Finds the operand on either side of an operator, and builds rewrites from
// templates.

package translate

import (
	"strconv"
	"strings"
)

// atom reports whether n can stand alone as an operand: a name, a literal, a
// hole, a group, or something a rule already rewrote.
func atom(n *node) bool {
	if n.kids != nil {
		return true
	}
	switch n.tok.kind {
	case ident, str, num, hole, raw:
		return true
	case word:
		return !keyword(n.tok.upper())
	}
	return false
}

// operandBefore is where the operand ending at or before i begins: a dotted
// name, a call with its arguments, or one atom. -1 when there is none.
func operandBefore(ns []*node, i int) int {
	j := prevSolid(ns, i)
	if j < 0 || !atom(ns[j]) {
		return -1
	}
	if ns[j].group() && j > 0 && ns[j-1].tok.kind == word { // f(…)
		j--
	}
	for j >= 2 && ns[j-1].tok.is(".") && (ns[j-2].tok.kind == word || ns[j-2].tok.kind == ident) {
		j -= 2
	}
	return j
}

// operandAfter is one past the end of the operand starting at or after i. -1
// when there is none.
func operandAfter(ns []*node, i int) int {
	j := nextSolid(ns, i)
	if j < 0 || !atom(ns[j]) {
		return -1
	}
	for j+2 < len(ns) && ns[j+1].tok.is(".") && (ns[j+2].tok.kind == word || ns[j+2].tok.kind == ident) {
		j += 2
	}
	if ns[j].tok.kind == word && j+1 < len(ns) && ns[j+1].group() {
		j++
	}
	return j + 1
}

// fill builds a bare node from a template, where $1…$9 stand for the given
// node lists and everything else is written as is. The argument nodes are the
// originals, so a note already on one keeps its place.
func fill(tpl string, parts ...[]*node) *node {
	out := &node{bare: true, kids: []*node{}}
	for tpl != "" {
		k := strings.IndexByte(tpl, '$')
		if k < 0 || k+1 >= len(tpl) || tpl[k+1] < '1' || tpl[k+1] > '9' {
			if k < 0 || k+1 >= len(tpl) {
				out.kids = append(out.kids, rawNode(tpl))
				break
			}
			out.kids = append(out.kids, rawNode(tpl[:k+1]))
			tpl = tpl[k+1:]
			continue
		}
		if k > 0 {
			out.kids = append(out.kids, rawNode(tpl[:k]))
		}
		n, _ := strconv.Atoi(tpl[k+1 : k+2])
		if n <= len(parts) {
			out.kids = append(out.kids, parts[n-1]...)
		}
		tpl = tpl[k+2:]
	}
	return out
}

// words are node lists of plain text, for building a template's arguments.
func words(s string) []*node { return []*node{rawNode(s)} }

// keyword reports whether w is a word that never names a column, so it can
// never be an operand.
func keyword(w string) bool {
	switch w {
	case "SELECT", "FROM", "WHERE", "AND", "OR", "NOT", "ON", "AS", "IN", "IS",
		"JOIN", "LEFT", "RIGHT", "INNER", "OUTER", "FULL", "CROSS", "GROUP", "ORDER",
		"BY", "HAVING", "LIMIT", "OFFSET", "UNION", "ALL", "DISTINCT", "CASE",
		"WHEN", "THEN", "ELSE", "END", "LIKE", "ILIKE", "BETWEEN", "INTERVAL",
		"WITH", "TOP", "OVER", "PARTITION", "SEPARATOR", "ASC", "DESC", "EXISTS":
		return true
	}
	return false
}
