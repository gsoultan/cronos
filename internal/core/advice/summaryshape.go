// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reading what a normalized statement sums and what it groups by, for the
// summary rule.

package advice

import "strings"

// measure is one aggregate a statement returns: sum(amount) is sum of amount,
// count(*) is count of "*".
type measure struct {
	Fn  string
	Col string
}

// grouping is a column a summary keeps, at full grain or by day.
type grouping struct {
	Col string
	Day bool
}

// shape is what an aggregate statement computes, read from its outermost
// SELECT and GROUP BY.
type shape struct {
	measures []measure
	groups   []grouping
}

var aggregates = map[string]bool{"sum": true, "count": true, "avg": true, "min": true, "max": true}

/*
shapeOf reads the aggregates in a normalized statement's outermost SELECT and
the columns of its GROUP BY. False when it is not an aggregate, or computes
something a summary cannot hold and still answer: a distinct count, an
aggregate of an expression, an aggregate inside another function.
*/
func shapeOf(statement string) (shape, bool) {
	toks := token.FindAllString(strings.ToLower(statement), -1)
	list, rest, ok := selectList(toks)
	if !ok {
		return shape{}, false
	}
	var sh shape
	for _, item := range split(list) {
		m, isAgg, fine := measureOf(item)
		if !fine {
			return shape{}, false
		}
		if isAgg {
			sh.measures = append(sh.measures, m)
		}
	}
	groups, fine := groupBy(rest)
	sh.groups = groups
	return sh, fine && len(sh.measures) > 0
}

// selectList is the outermost SELECT's items, and the tokens after its FROM.
func selectList(toks []string) (list, rest []string, ok bool) {
	if len(toks) == 0 || toks[0] != "select" {
		return nil, nil, false
	}
	depth := 0
	for i := 1; i < len(toks); i++ {
		switch toks[i] {
		case "(":
			depth++
		case ")":
			depth--
		case "from":
			if depth == 0 {
				return toks[1:i], toks[i+1:], true
			}
		}
	}
	return nil, nil, false
}

// split cuts a list at its own commas, not its functions' arguments'.
func split(toks []string) [][]string {
	var out [][]string
	depth, from := 0, 0
	for i, t := range toks {
		switch {
		case t == "(":
			depth++
		case t == ")":
			depth--
		case t == "," && depth == 0:
			out = append(out, toks[from:i])
			from = i + 1
		}
	}
	return append(out, toks[from:])
}

// measureOf reads one SELECT item: an aggregate of one column or of every
// row, or something else that holds no aggregate at all.
func measureOf(item []string) (m measure, isAgg, fine bool) {
	if len(item) >= 3 && aggregates[item[0]] && item[1] == "(" {
		args := item[2:closing(item, 1)]
		var cols []string
		for _, a := range args {
			switch {
			case a == "distinct", a == "(" || a == ")":
				return measure{}, false, false
			case a != "?" && a != ",":
				cols = append(cols, bare(a))
			}
		}
		if len(cols) > 1 {
			return measure{}, false, false
		}
		m = measure{Fn: item[0], Col: "*"}
		if len(cols) == 1 {
			m.Col = cols[0]
		}
		return m, true, true
	}
	for _, t := range item {
		if aggregates[t] {
			return measure{}, false, false
		}
	}
	return measure{}, false, true
}

// closing is the index of the ")" matching the "(" at open, or len(toks).
func closing(toks []string, open int) int {
	depth := 0
	for i := open; i < len(toks); i++ {
		switch toks[i] {
		case "(":
			depth++
		case ")":
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(toks)
}
