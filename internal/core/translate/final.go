// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// FINAL after every read of a table whose rows are replaced in place.

package translate

import "strings"

// finals adds FINAL after each table Options.Final names, behind its alias,
// where ClickHouse expects it. A table already read with FINAL is left.
func (tr *translator) finals(ns []*node) []*node {
	if tr.to != ClickHouse || len(tr.opts.Final) == 0 {
		return ns
	}
	spans := tablesAt(ns)
	for k := len(spans) - 1; k >= 0; k-- {
		s := spans[k]
		if !tr.replaced(s.name) {
			continue
		}
		if j := nextSolid(ns, s.end); j > 0 && ns[j].tok.is("FINAL") {
			continue
		}
		ns = splice(ns, s.end, s.end, rawNode(" FINAL"))
		tr.change("FINAL on tables whose rows are replaced")
	}
	return ns
}

func (tr *translator) replaced(name string) bool {
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	for _, f := range tr.opts.Final {
		if strings.EqualFold(f, name) {
			return true
		}
	}
	return false
}
