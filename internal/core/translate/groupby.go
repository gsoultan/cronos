// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// GROUP BY written out in full, for SQL Server.

package translate

import "strings"

// groupBy replaces an alias or a position in GROUP BY with the expression it
// stands for. Every other database here accepts GROUP BY m and GROUP BY 1;
// SQL Server answers "Invalid column name 'm'".
func (tr *translator) groupBy(ns []*node) []*node {
	if tr.to != SQLServer {
		return ns
	}
	g := find(ns, "GROUP")
	if g < 0 {
		return ns
	}
	if by := nextSolid(ns, g+1); by < 0 || !ns[by].tok.is("BY") {
		return ns
	} else {
		g = by + 1
	}
	exprs, aliases := selectList(ns)
	end := g
	for end < len(ns) && !clauseEnd(ns[end]) {
		end++
	}
	for _, item := range splitAt(ns[g:end], ",") {
		if len(item) != 1 {
			continue
		}
		n := item[0]
		var expr []*node
		if n.tok.kind == num {
			if i := atoi(n.tok.text); i >= 1 && i <= len(exprs) {
				expr = exprs[i-1]
			}
		} else if n.tok.kind == word || n.tok.kind == ident {
			expr = aliases[strings.ToLower(nameOf(n))]
		}
		if expr != nil {
			*n = *fill("$1", expr)
			tr.change("GROUP BY written out, since SQL Server groups by neither an alias nor a position")
		}
	}
	return ns
}

// selectList is this level's selected expressions in order, and those with
// an alias by it.
func selectList(ns []*node) ([][]*node, map[string][]*node) {
	sel, from := find(ns, "SELECT"), find(ns, "FROM")
	if sel < 0 || from < sel {
		return nil, nil
	}
	list := ns[sel+1 : from]
	for k := nextSolid(list, 0); k >= 0 && (list[k].tok.is("DISTINCT") || list[k].tok.is("ALL") || topCap(list[k])); k = nextSolid(list, 0) {
		list = list[k+1:]
	}
	var exprs [][]*node
	aliases := map[string][]*node{}
	for _, item := range splitAt(list, ",") {
		expr := item
		if len(item) >= 3 && item[len(item)-2].tok.is("AS") {
			expr = trim(item[:len(item)-2])
			aliases[strings.ToLower(nameOf(item[len(item)-1]))] = expr
		}
		exprs = append(exprs, expr)
	}
	return exprs, aliases
}

// splitAt cuts ns at the top-level separator, trimming each piece to what
// carries meaning.
func splitAt(ns []*node, sep string) [][]*node {
	var out [][]*node
	start := 0
	for i, n := range ns {
		if n.tok.is(sep) {
			out = append(out, solids(ns[start:i]))
			start = i + 1
		}
	}
	return append(out, solids(ns[start:]))
}

// solids is ns without its spacing and comments.
func solids(ns []*node) []*node {
	var out []*node
	for _, n := range ns {
		if solid(n) {
			out = append(out, n)
		}
	}
	return out
}

func clauseEnd(n *node) bool {
	switch n.tok.upper() {
	case "HAVING", "ORDER", "LIMIT", "OFFSET", "UNION", "WINDOW", ";":
		return n.tok.kind == word || n.tok.kind == punct
	}
	return false
}

// nameOf is the name a word or a quoted name stands for.
func nameOf(n *node) string {
	if n.tok.kind == ident {
		return n.tok.val
	}
	return n.tok.text
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// topCap reports whether n is the TOP (n) limits wrote after SELECT.
func topCap(n *node) bool {
	return n.bare && len(n.kids) > 0 && strings.HasPrefix(n.kids[0].tok.text, " TOP (")
}
