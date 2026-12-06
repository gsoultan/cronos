// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Finds the tables a statement level reads, and the names it gives them.

package translate

import "strings"

// tableSpan is one table in a FROM or JOIN clause: where its name starts, one
// past its alias, the name as the database knows it and the alias the query
// uses.
type tableSpan struct {
	start, end  int
	name, alias string
}

// joinWords are the words that start or continue a FROM clause's table list.
var joinWords = map[string]bool{"FROM": true, "JOIN": true}

// tablesAt finds the tables named at this level. A subquery in FROM is a
// group, and is its own level.
func tablesAt(ns []*node) []tableSpan {
	var out []tableSpan
	inFrom := false
	for i := 0; i < len(ns); i++ {
		n := ns[i]
		switch {
		case n.tok.kind == word && joinWords[n.tok.upper()]:
			inFrom = true
			if s, ok := tableAt(ns, i+1); ok {
				out = append(out, s)
				i = s.end - 1
			}
		case inFrom && n.tok.is(","):
			if s, ok := tableAt(ns, i+1); ok {
				out = append(out, s)
				i = s.end - 1
			}
		case n.tok.kind == word && endsFrom[n.tok.upper()]:
			inFrom = false
		}
	}
	return out
}

var endsFrom = map[string]bool{"WHERE": true, "GROUP": true, "ORDER": true, "HAVING": true,
	"LIMIT": true, "UNION": true, "ON": true, "USING": true, "SETTINGS": true}

// tableAt reads a dotted table name starting at or after i, and its alias.
func tableAt(ns []*node, i int) (tableSpan, bool) {
	j := nextSolid(ns, i)
	if j < 0 || !nameNode(ns[j]) || keyword(ns[j].tok.upper()) {
		return tableSpan{}, false
	}
	s := tableSpan{start: j}
	parts := []string{nameOf(ns[j])}
	for j+2 < len(ns) && ns[j+1].tok.is(".") && nameNode(ns[j+2]) {
		j += 2
		parts = append(parts, nameOf(ns[j]))
	}
	s.name, s.end = strings.Join(parts, "."), j+1
	k := nextSolid(ns, s.end)
	if k > 0 && ns[k].tok.is("AS") {
		k = nextSolid(ns, k+1)
	}
	if k > 0 && nameNode(ns[k]) && !keyword(ns[k].tok.upper()) && !aliasStop[ns[k].tok.upper()] {
		s.alias, s.end = nameOf(ns[k]), k+1
	}
	return s, true
}

// aliasStop are words that may follow a table and are not its alias.
var aliasStop = map[string]bool{"WHERE": true, "GROUP": true, "ORDER": true, "HAVING": true, "LIMIT": true,
	"JOIN": true, "INNER": true, "LEFT": true, "RIGHT": true, "FULL": true, "CROSS": true, "ON": true,
	"USING": true, "FINAL": true, "UNION": true, "OFFSET": true, "WITH": true, "SETTINGS": true,
	"SAMPLE": true, "PREWHERE": true, "NATURAL": true, "OUTER": true, "WINDOW": true, "FETCH": true}

func nameNode(n *node) bool { return n.tok.kind == word || n.tok.kind == ident }
