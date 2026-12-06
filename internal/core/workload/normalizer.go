// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// normalizer is the scanner behind Normalize.

package workload

import (
	"strings"
	"unicode"
)

type normalizer struct {
	in   string
	i    int
	out  *strings.Builder
	last string
}

func (n *normalizer) run() {
	for n.i < len(n.in) {
		c := n.in[n.i]
		switch {
		case c == '\'':
			n.skipQuoted('\'')
			n.emit("?")
		case strings.IndexByte("NnEeXxBb", c) >= 0 && n.peek(1) == '\'' && !n.inWord():
			// N'…', E'…', X'…' and B'…' are strings and bytes with a prefix.
			n.i++
			n.skipQuoted('\'')
			n.emit("?")
		case c == '"' || c == '`':
			n.copyQuoted(c)
		case c == '-' && n.peek(1) == '-':
			n.skipLine()
		case c == '/' && n.peek(1) == '*':
			n.skipBlock()
		case c == '$' && isDigit(n.peek(1)), c == '@' && n.peek(1) == 'p' && isDigit(n.peek(2)):
			n.skipWord(1)
			n.emit("?")
		case c == ':' && isWordStart(n.peek(1)) && n.peekBack() != ':':
			n.skipWord(1)
			n.emit("?")
		case isDigit(c) && !n.inWord():
			n.skipNumber()
			n.emit("?")
		case unicode.IsSpace(rune(c)):
			n.i++
		default:
			n.word()
		}
	}
}

// emit writes a token. Tokens are separated by one space whatever the input
// had, except around parentheses and before commas, so one statement written
// with different spacing normalizes to the same text.
func (n *normalizer) emit(tok string) {
	if n.out.Len() > 0 && n.spaceBefore(tok) {
		n.out.WriteByte(' ')
	}
	n.out.WriteString(tok)
	n.last = tok
}

func (n *normalizer) spaceBefore(tok string) bool {
	switch {
	case n.last == "(":
		return false
	case tok == ")" || tok == ",":
		return false
	case tok == "(":
		return keywords[n.last]
	}
	return true
}

// keywords are the words a parenthesis after which is not a function call.
var keywords = map[string]bool{
	"in": true, "from": true, "join": true, "as": true, "and": true, "or": true,
	"not": true, "exists": true, "over": true, "values": true, "on": true,
	"where": true, "select": true, "by": true, "when": true, "then": true,
	"else": true, "union": true, "all": true, "with": true, ",": true, "=": true,
}

// word copies an identifier or keyword lowercased, a run of operator bytes as
// one token, or one other punctuation byte.
func (n *normalizer) word() {
	start := n.i
	switch {
	case isWordByte(n.in[n.i]):
		for n.i < len(n.in) && isWordByte(n.in[n.i]) {
			n.i++
		}
		n.emit(strings.ToLower(n.in[start:n.i]))
	case strings.IndexByte(operators, n.in[n.i]) >= 0:
		for n.i < len(n.in) && strings.IndexByte(operators, n.in[n.i]) >= 0 {
			n.i++
		}
		n.emit(n.in[start:n.i])
	default:
		n.i++
		n.emit(n.in[start:n.i])
	}
}

const operators = "<>=!:|+-*/%&^~"

func (n *normalizer) skipQuoted(q byte) {
	n.i++
	for n.i < len(n.in) {
		if n.in[n.i] == q {
			if n.peek(1) == q {
				n.i += 2
				continue
			}
			n.i++
			return
		}
		n.i++
	}
}

// copyQuoted keeps a quoted identifier as written: "Region" and region can be
// different columns.
func (n *normalizer) copyQuoted(q byte) {
	start := n.i
	n.skipQuoted(q)
	n.emit(n.in[start:n.i])
}
