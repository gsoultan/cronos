// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Translate rewrites a statement written for one database so another runs it.

package translate

import (
	"fmt"
	"strings"
)

// translator carries one translation's direction and what it has found.
type translator struct {
	from, to Database
	opts     Options
	changes  []string
	notes    []string
}

// Translate rewrites sql, written for from, so that to runs it.
//
// The same database on both sides returns sql unchanged. A statement that
// cannot be cut into tokens is an error; a construct with no faithful
// equivalent is not — it comes back as a Note.
func Translate(sql string, from, to Database) (Translation, error) {
	return TranslateWith(sql, from, to, Options{})
}

// TranslateWith is Translate, told more about the target than its dialect.
func TranslateWith(sql string, from, to Database, opts Options) (Translation, error) {
	if err := supported(from, to); err != nil {
		return Translation{}, err
	}
	if from == to && len(opts.Final) == 0 {
		return Translation{From: from, To: to, SQL: sql}, nil
	}
	toks, err := lex(sql, from)
	if err != nil {
		return Translation{}, err
	}
	ns, err := tree(toks)
	if err != nil {
		return Translation{}, err
	}
	tr := &translator{from: from, to: to, opts: opts}
	ns = tr.level(ns)
	tr.leftovers(ns)
	return tr.result(ns), nil
}

func supported(dbs ...Database) error {
	for _, d := range dbs {
		if d.Title() == string(d) {
			return fmt.Errorf("%w: no SQL dialect %q", ErrUnsupported, d)
		}
	}
	return nil
}

// level rewrites one parenthesised level, its groups first: a function's
// arguments are already in the target's terms when the function is.
func (tr *translator) level(ns []*node) []*node {
	for _, n := range ns {
		if n.group() {
			n.kids = tr.level(n.kids)
		}
	}
	for _, rule := range []func([]*node) []*node{
		tr.names, tr.schemas, tr.literals, tr.functions, tr.suspects,
		tr.keywords, tr.casts, tr.intervals, tr.concat, tr.limits, tr.groupBy, tr.finals,
	} {
		ns = rule(ns)
	}
	return ns
}

// change records a kind of rewrite once, however often it happens.
func (tr *translator) change(what string) {
	for _, c := range tr.changes {
		if c == what {
			return
		}
	}
	tr.changes = append(tr.changes, what)
}

// note attaches a remark to n, to be numbered by the line n is written on.
func (tr *translator) note(n *node, text string) {
	n.notes = append(n.notes, len(tr.notes))
	tr.notes = append(tr.notes, text)
}

func (tr *translator) result(ns []*node) Translation {
	var b strings.Builder
	lines := map[int]int{}
	write(&b, ns, lines)
	t := Translation{From: tr.from, To: tr.to, SQL: b.String(), Changes: tr.changes}
	for i, text := range tr.notes {
		line, ok := lines[i]
		if !ok {
			line = 1 // on a node a later rule replaced; the statement is the best place
		}
		t.Notes = append(t.Notes, Note{Line: line, Text: text})
	}
	return t
}
