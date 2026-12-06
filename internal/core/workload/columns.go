// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ConditionColumns reads which columns a plan's normalized condition compares.

package workload

import "strings"

// comparators are the words and operators a column is compared with.
var comparators = map[string]bool{
	"=": true, "<": true, ">": true, "<=": true, ">=": true, "<>": true, "!=": true,
	"in": true, "like": true, "ilike": true, "between": true, "is": true, "~~": true,
}

/*
ConditionColumns reads the columns a normalized condition compares, in order,
each once.

Best effort and deliberately simple: the word before a comparator, with any
table qualifier, cast and quoting taken off. It reads "(region = ?) and
(ordered_at >= ?)" and Postgres's "((region) :: text = ? :: text)" alike,
which is the whole of what the index rules need — the columns a filter
narrows on, in the order it names them.
*/
func ConditionColumns(cond string) []string {
	toks := tokens(cond)
	var out []string
	seen := map[string]bool{}
	for i := 1; i < len(toks); i++ {
		if !comparators[toks[i]] {
			continue
		}
		col := before(toks, i)
		if col == "" || seen[col] {
			continue
		}
		seen[col] = true
		out = append(out, col)
	}
	return out
}

// tokens splits on spaces and parentheses and drops casts: "x :: text" is x.
func tokens(cond string) []string {
	f := strings.FieldsFunc(cond, func(r rune) bool { return r == ' ' || r == '(' || r == ')' || r == ',' })
	out := make([]string, 0, len(f))
	for i := 0; i < len(f); i++ {
		if f[i] == "::" {
			i++
			continue
		}
		out = append(out, strings.ToLower(f[i]))
	}
	return out
}

/*
before is the column a comparator at i compares: the nearest word before it,
passing over the values a function was handed, so SQL Server's
"convert_implicit(nvarchar(?), orders.region, ?) = ?" reads region. It stops
at a connective, so "a = ? and ? = b" never reads a for the second comparison.
*/
func before(toks []string, i int) string {
	for j := i - 1; j >= 0; j-- {
		switch t := toks[j]; {
		case t == "?":
			continue
		case t == "and" || t == "or" || t == "not" || comparators[t]:
			return ""
		default:
			return column(t)
		}
	}
	return ""
}

func column(tok string) string {
	tok = strings.Trim(tok, "\"`[]")
	if i := strings.LastIndexByte(tok, '.'); i >= 0 {
		tok = strings.Trim(tok[i+1:], "\"`[]")
	}
	if tok == "" || isDigit(tok[0]) || !isWordStart(tok[0]) {
		return ""
	}
	return tok
}
