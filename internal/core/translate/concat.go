// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// a || b, written as CONCAT where || means something else or nothing.

package translate

// concat rewrites a || b || c as CONCAT(a, b, c) for MySQL, where || is OR,
// and SQL Server, which has no such operator.
func (tr *translator) concat(ns []*node) []*node {
	if tr.from == MySQL {
		for _, n := range ns {
			if n.tok.is("||") {
				tr.note(n, "|| is OR in MySQL's default mode, not concatenation. Check what was meant.")
			}
		}
		return ns
	}
	if tr.to != MySQL && tr.to != SQLServer {
		return ns
	}
	for i := 0; i < len(ns); i++ {
		if !ns[i].tok.is("||") {
			continue
		}
		a := operandBefore(ns, i-1)
		if a < 0 {
			tr.note(ns[i], "A || here could not be read, so it was left as written. Use CONCAT(…).")
			continue
		}
		parts, end := chain(ns, a, i)
		if end < 0 {
			tr.note(ns[i], "A || here could not be read, so it was left as written. Use CONCAT(…).")
			continue
		}
		ns = splice(ns, a, end, joined(parts))
		i = a
		if tr.to == SQLServer {
			tr.change("|| as CONCAT, which treats a NULL as an empty string in SQL Server")
		} else {
			tr.change("|| as CONCAT")
		}
	}
	return ns
}

// chain collects the operands of a || b || … starting with ns[a:op], and
// returns them with one past the last.
func chain(ns []*node, a, op int) ([][]*node, int) {
	parts := [][]*node{trim(ns[a:op])}
	for {
		e := operandAfter(ns, op+1)
		if e < 0 {
			return nil, -1
		}
		parts = append(parts, trim(ns[op+1:e]))
		next := nextSolid(ns, e)
		if next < 0 || !ns[next].tok.is("||") {
			return parts, e
		}
		op = next
	}
}

func joined(parts [][]*node) *node {
	out := &node{bare: true, kids: []*node{rawNode("CONCAT(")}}
	for i, p := range parts {
		if i > 0 {
			out.kids = append(out.kids, rawNode(", "))
		}
		out.kids = append(out.kids, p...)
	}
	out.kids = append(out.kids, rawNode(")"))
	return out
}
