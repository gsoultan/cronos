// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Intervals, and a date moved by one.

package translate

import (
	"regexp"
	"strings"
)

// interval is a number of one unit of time, whoever wrote it.
type interval struct {
	n    []*node // the count: a number, a hole or an expression
	unit string
}

var intervalText = regexp.MustCompile(`^\s*(-?\d+)\s*([A-Za-z]+)\s*$`)

// readInterval reads the interval whose INTERVAL keyword is at i: Postgres's
// INTERVAL '3 months', and the INTERVAL 3 MONTH and INTERVAL '3' MONTH of
// MySQL and ClickHouse. It returns one past its end, or -1.
func readInterval(ns []*node, i int) (interval, int) {
	j := nextSolid(ns, i+1)
	if j < 0 {
		return interval{}, -1
	}
	if ns[j].tok.kind == str {
		if m := intervalText.FindStringSubmatch(ns[j].tok.val); m != nil {
			return interval{n: words(m[1]), unit: unitOf(m[2])}, j + 1
		}
	}
	end := operandAfter(ns, j)
	u := nextSolid(ns, max(end, 0))
	if end < 0 || u < 0 || ns[u].tok.kind != word || !periods[unitOf(ns[u].tok.text)] &&
		unitOf(ns[u].tok.text) != "minute" && unitOf(ns[u].tok.text) != "second" {
		return interval{}, -1
	}
	n := trim(ns[j:end])
	if len(n) == 1 && n[0].tok.kind == str {
		n = words(n[0].tok.val)
	}
	return interval{n: n, unit: unitOf(ns[u].tok.text)}, u + 1
}

// literal reports whether the count is a plain number, which Postgres can
// write inside the interval's string.
func (iv interval) literal() bool {
	return len(iv.n) == 1 && regexp.MustCompile(`^-?\d+$`).MatchString(text(iv.n))
}

// spell writes the interval on its own, where the target has a way to.
func (tr *translator) spellInterval(iv interval) *node {
	switch {
	case tr.to.postgresLike() && iv.literal():
		return fill("INTERVAL '" + text(iv.n) + " " + iv.unit + "'")
	case tr.to.postgresLike():
		return fill("($1 * INTERVAL '1 "+iv.unit+"')", iv.n)
	}
	return fill("INTERVAL $1 "+strings.ToUpper(iv.unit), iv.n)
}

// add writes x moved by sign × the interval.
func (tr *translator) add(x []*node, iv interval, sign string) *node {
	tr.change("Date arithmetic")
	x = tr.dateArg(x)
	n := iv.n
	if sign == "-" {
		n = append(append(words("-("), n...), rawNode(")"))
		if iv.literal() {
			n = words(negate(text(iv.n)))
		}
		iv.n = n
	}
	switch tr.to {
	case SQLServer:
		return fill("DATEADD("+iv.unit+", $1, $2)", n, x)
	case MySQL:
		return fill("DATE_ADD($1, $2)", x, []*node{tr.spellInterval(iv)})
	case ClickHouse:
		return fill("add"+strings.ToUpper(iv.unit[:1])+iv.unit[1:]+"s($1, $2)", x, n)
	case SQLite:
		return tr.sqliteAdd(x, iv)
	}
	return fill("($1 + $2)", x, []*node{tr.spellInterval(iv)})
}

// sqliteAdd moves a date with SQLite's modifiers, which know no quarter and no
// week: those become three months and seven days.
func (tr *translator) sqliteAdd(x []*node, iv interval) *node {
	unit, n := iv.unit, iv.n
	switch unit {
	case "quarter":
		unit, n = "month", append(append(words("3 * ("), n...), rawNode(")"))
	case "week":
		unit, n = "day", append(append(words("7 * ("), n...), rawNode(")"))
	}
	if len(n) == 1 && iv.literal() {
		return fill("datetime($1, '"+text(n)+" "+unit+"s')", x)
	}
	return fill("datetime($1, ($2) || ' "+unit+"s')", x, n)
}

func negate(n string) string {
	if strings.HasPrefix(n, "-") {
		return n[1:]
	}
	return "-" + n
}

// sameIntervals reports whether both databases write intervals one way, so
// there is nothing to rewrite.
func (tr *translator) sameIntervals() bool {
	group := func(d Database) int {
		switch d {
		case Postgres, DuckDB:
			return 1
		case MySQL, ClickHouse:
			return 2
		}
		return 0
	}
	return group(tr.from) != 0 && group(tr.from) == group(tr.to)
}

// intervals rewrites INTERVAL literals: x ± INTERVAL … as the target moves a
// date, and an interval on its own as the target spells one.
func (tr *translator) intervals(ns []*node) []*node {
	same := tr.sameIntervals()
	for i := 0; i < len(ns); i++ {
		if !ns[i].tok.is("INTERVAL") {
			continue
		}
		iv, end := readInterval(ns, i)
		if end < 0 {
			tr.note(ns[i], "This interval could not be read, so it was left as written. Give it one number and one unit.")
			continue
		}
		op := prevSolid(ns, i-1)
		if same { // nothing to rewrite, but a DATE_ADD around it reads it
			n := &node{bare: true, kids: append([]*node{}, ns[i:end]...), iv: &iv}
			ns = splice(ns, i, end, n)
			continue
		}
		if op >= 0 && (ns[op].tok.is("+") || ns[op].tok.is("-")) {
			if a := operandBefore(ns, op-1); a >= 0 {
				ns = splice(ns, a, end, tr.add(trim(ns[a:op]), iv, ns[op].tok.text))
				i = a
				continue
			}
		}
		n := tr.spellInterval(iv)
		n.iv = &iv
		ns = splice(ns, i, end, n)
		tr.change("Intervals")
	}
	return ns
}

// leftovers notes the intervals no call or operator took, in a target that
// cannot write one on its own.
func (tr *translator) leftovers(ns []*node) {
	for _, n := range ns {
		if n.iv != nil && n.bare && (tr.to == SQLServer || tr.to == SQLite) {
			tr.note(n, tr.to.Title()+" has no interval type. Move the date with "+
				map[Database]string{SQLServer: "DATEADD", SQLite: "datetime(x, '+3 months')"}[tr.to]+" instead.")
		}
		if n.kids != nil {
			tr.leftovers(n.kids)
		}
	}
}

// dateArg types a string literal a date function was given. SQL Server and
// MySQL read '2026-07-01' as a date where one is expected; Postgres reads an
// untyped literal beside an interval as another interval, and ClickHouse
// refuses a String where a DateTime goes.
func (tr *translator) dateArg(x []*node) []*node {
	if len(x) != 1 || x[0].tok.kind != str {
		return x
	}
	switch tr.to {
	case Postgres, DuckDB:
		return []*node{fill("TIMESTAMP $1", x)}
	case ClickHouse:
		return []*node{fill("toDateTime($1)", x)}
	}
	return x
}
