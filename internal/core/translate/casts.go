// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Postgres's x::type, written as a CAST where the target has no such operator.

package translate

import "strings"

// casts rewrites x::type as CAST(x AS type) for the databases without `::`.
// Chained casts work left to right: the first CAST is the operand of the next.
func (tr *translator) casts(ns []*node) []*node {
	if tr.to.postgresLike() {
		return ns
	}
	for i := 0; i < len(ns); i++ {
		if !ns[i].tok.is("::") {
			continue
		}
		a := operandBefore(ns, i-1)
		t, end := typeAfter(ns, i+1)
		if a < 0 || end < 0 {
			tr.note(ns[i], "A :: cast here could not be read, so it was left as written.")
			continue
		}
		c := tr.cast(trim(ns[a:i]), t, ns[i])
		ns = splice(ns, a, end, c)
		i = a
		tr.change("Casts")
	}
	return ns
}

// typeAfter reads a type name starting at or after i — one word, the
// multi-word names that are one type, and a (precision) — returning its text
// and one past its end.
func typeAfter(ns []*node, i int) (string, int) {
	j := nextSolid(ns, i)
	if j < 0 || ns[j].tok.kind != word {
		return "", -1
	}
	name, end := ns[j].tok.text, j+1
	for k := nextSolid(ns, end); k > 0 && ns[k].tok.kind == word; k = nextSolid(ns, end) {
		longer := name + " " + ns[k].tok.text
		if !typePrefix(longer) {
			break
		}
		name, end = longer, k+1
	}
	if end < len(ns) && ns[end].group() {
		name += "(" + text(ns[end].kids) + ")"
		end++
	}
	return name, end
}

// typePrefix reports whether s begins some multi-word type name.
func typePrefix(s string) bool {
	s = strings.ToLower(s)
	for name := range typeFamilies {
		if strings.HasPrefix(name, s) {
			return true
		}
	}
	return false
}
