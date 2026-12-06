// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Cuts a statement into tokens, the way the source database would.

package translate

import (
	"fmt"
	"strings"
)

type kind int

const (
	space   kind = iota // whitespace, kept as written
	comment             // -- or /* */, kept as written
	word                // a keyword or an unquoted name
	ident               // a quoted name; val is the name itself
	str                 // a string literal; val is its value
	num                 // a number
	hole                // a {{ ... }} template hole, never touched
	punct               // an operator or punctuation, possibly two runes
	raw                 // text a rule wrote, emitted as is
)

// token is one piece of a statement. text is how it is written; val is what
// it means, for the kinds where those differ.
type token struct {
	kind kind
	text string
	val  string
}

// upper is the token's text in capitals, for matching keywords.
func (t token) upper() string { return strings.ToUpper(t.text) }

// is reports whether t is the keyword or punctuation s, ignoring case.
func (t token) is(s string) bool {
	return (t.kind == word || t.kind == punct) && strings.EqualFold(t.text, s)
}

// lexer reads one statement as the source database reads it. The databases
// disagree about what a double quote opens and whether a backslash escapes,
// and reading those wrong turns a string into a name or swallows a quote.
type lexer struct {
	src       string
	i         int
	from      Database
	toks      []token
	backslash bool // a backslash escapes inside strings
	dquoteStr bool // "..." is a string, not a name
}

func lex(src string, from Database) ([]token, error) {
	l := &lexer{src: src, from: from,
		backslash: from == MySQL || from == ClickHouse,
		dquoteStr: from == MySQL}
	for l.i < len(l.src) {
		if err := l.next(); err != nil {
			return nil, err
		}
	}
	return l.toks, nil
}

func (l *lexer) emit(k kind, end int, val string) {
	l.toks = append(l.toks, token{kind: k, text: l.src[l.i:end], val: val})
	l.i = end
}

func (l *lexer) next() error {
	c, rest := l.src[l.i], l.src[l.i:]
	switch {
	case isSpace(c):
		l.emit(space, l.scan(isSpace), "")
	case strings.HasPrefix(rest, "--") || (c == '#' && l.from == MySQL):
		end := strings.IndexByte(rest, '\n')
		if end < 0 {
			end = len(rest)
		}
		l.emit(comment, l.i+end, "")
	case strings.HasPrefix(rest, "/*"):
		return l.until("*/", comment)
	case strings.HasPrefix(rest, "{{"):
		return l.until("}}", hole)
	case c == '\'':
		return l.quoted('\'', str)
	case c == '"' && l.dquoteStr:
		return l.quoted('"', str)
	case c == '"' || c == '`':
		return l.quoted(c, ident)
	case c == '[' && (l.from == SQLServer || l.from == SQLite):
		return l.bracket()
	case (c == 'N' || c == 'n') && l.from == SQLServer && strings.HasPrefix(rest[1:], "'"):
		l.i++ // N'…' is a Unicode string; every other database's strings already are
		return l.quoted('\'', str)
	case isDigit(c) || (c == '.' && len(rest) > 1 && isDigit(rest[1])):
		l.emit(num, l.scan(isNumber), "")
	case isWordStart(c):
		l.emit(word, l.scan(isWordPart), "")
	default:
		l.emit(punct, l.i+punctLen(rest), "")
	}
	return nil
}

func (l *lexer) scan(ok func(byte) bool) int {
	j := l.i
	for j < len(l.src) && ok(l.src[j]) {
		j++
	}
	return j
}

func (l *lexer) until(end string, k kind) error {
	n := strings.Index(l.src[l.i+2:], end)
	if n < 0 {
		return fmt.Errorf("%w: %q is never closed", ErrUnreadable, l.src[l.i:l.i+2])
	}
	l.emit(k, l.i+2+n+len(end), "")
	return nil
}

// quoted reads a string or quoted name closed by q, where a doubled q is one
// q, and — in the databases that allow it — a backslash escapes the next
// character.
func (l *lexer) quoted(q byte, k kind) error {
	var val strings.Builder
	for j := l.i + 1; j < len(l.src); j++ {
		c := l.src[j]
		switch {
		case c == '\\' && l.backslash && k == str && j+1 < len(l.src):
			j++
			val.WriteByte(unescape(l.src[j]))
		case c == q && j+1 < len(l.src) && l.src[j+1] == q:
			j++
			val.WriteByte(q)
		case c == q:
			l.emit(k, j+1, val.String())
			return nil
		default:
			val.WriteByte(c)
		}
	}
	return fmt.Errorf("%w: a %c is never closed", ErrUnreadable, q)
}

func (l *lexer) bracket() error {
	n := strings.IndexByte(l.src[l.i:], ']')
	if n < 0 {
		return fmt.Errorf("%w: a [ is never closed", ErrUnreadable)
	}
	l.emit(ident, l.i+n+1, l.src[l.i+1:l.i+n])
	return nil
}

func unescape(c byte) byte {
	switch c {
	case 'n':
		return '\n'
	case 't':
		return '\t'
	case 'r':
		return '\r'
	case '0':
		return 0
	}
	return c
}

// punctLen is how long the operator at the start of s is: the two-rune ones
// the rules look for, and one rune for everything else.
func punctLen(s string) int {
	for _, op := range []string{"::", "||", "<=", ">=", "<>", "!=", "!~", "~*"} {
		if strings.HasPrefix(s, op) {
			return 2
		}
	}
	return 1
}

func isSpace(c byte) bool  { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }
func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
func isNumber(c byte) bool { return isDigit(c) || c == '.' || c == 'e' || c == 'E' }
func isWordStart(c byte) bool {
	return c == '_' || c == '@' || c == '$' || (c|0x20 >= 'a' && c|0x20 <= 'z') || c >= 0x80
}
func isWordPart(c byte) bool { return isWordStart(c) || isDigit(c) }
