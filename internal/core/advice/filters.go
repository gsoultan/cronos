// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reading which columns a normalized statement filters on, and how.

package advice

import (
	"regexp"
	"strings"
)

// filter is one comparison in a statement's WHERE: the column, the operator,
// and the function the column was wrapped in, if any.
type filter struct {
	Column string
	Op     string
	Func   string
}

func (f filter) equality() bool { return f.Op == "=" || f.Op == "in" || f.Op == "is" }

func (f filter) ranged() bool {
	switch f.Op {
	case "<", ">", "<=", ">=", "between":
		return true
	}
	return false
}

var token = regexp.MustCompile(`"[^"]*"|\x60[^\x60]*\x60|\[[^\]]*\]|[a-z_][a-z0-9_$.]*|\?|<=|>=|<>|!=|=|<|>|\(|\)|,`)

var compares = map[string]bool{"=": true, "<": true, ">": true, "<=": true, ">=": true,
	"<>": true, "!=": true, "in": true, "like": true, "ilike": true, "between": true, "is": true}

// ends are the words that close a WHERE clause at its own depth.
var ends = map[string]bool{"group": true, "order": true, "limit": true, "having": true,
	"union": true, "offset": true, "fetch": true, "window": true, "settings": true}

/*
filters reads the comparisons in every WHERE clause of a normalized statement,
subqueries' included. Each is the column compared, with qualifier and quotes
taken off, and the function around it — "date_trunc(?, ordered_at) >= ?" is
ordered_at, compared by >=, inside date_trunc.
*/
func filters(statement string) []filter {
	toks := token.FindAllString(strings.ToLower(statement), -1)
	var out []filter
	depth, where := 0, -1
	for i, t := range toks {
		switch {
		case t == "(":
			depth++
		case t == ")":
			if depth--; where > depth {
				where = -1
			}
		case t == "where":
			where = depth
		case where == depth && ends[t]:
			where = -1
		case where >= 0 && compares[t] && i > 0:
			if f, ok := compared(toks, i); ok {
				f.Op = t
				out = append(out, f)
			}
		}
	}
	return out
}

// compared is the column before the comparator at i, looking through one
// function call: "lower(name) =" is name inside lower.
func compared(toks []string, i int) (filter, bool) {
	j := i - 1
	if toks[j] != ")" {
		c := bare(toks[j])
		return filter{Column: c}, c != "" && c != "?"
	}
	depth := 0
	for k := j; k >= 0; k-- {
		switch toks[k] {
		case ")":
			depth++
		case "(":
			if depth--; depth == 0 && k > 0 {
				return inside(toks[k+1:j], bare(toks[k-1]))
			}
		}
	}
	return filter{}, false
}

// inside is the first column among a function's arguments: not a value, not
// a type name a cast names after "as".
func inside(args []string, fn string) (filter, bool) {
	for i, a := range args {
		if a == "?" || a == "," || a == "(" || a == ")" || (i > 0 && args[i-1] == "as") || a == "as" {
			continue
		}
		if i+1 < len(args) && args[i+1] == "(" {
			continue
		}
		return filter{Column: bare(a), Func: fn}, true
	}
	return filter{}, false
}

// bare is a column without its qualifier or quotes.
func bare(tok string) string {
	if i := strings.LastIndexByte(tok, '.'); i >= 0 {
		tok = tok[i+1:]
	}
	return strings.Trim(tok, "\"\x60[]")
}
