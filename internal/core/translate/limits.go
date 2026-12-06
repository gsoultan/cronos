// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A row cap: SQL Server's TOP before the columns, everyone else's LIMIT after
// the statement.

package translate

// rowCap is a statement's row cap, however it was written: where its clause
// sits, how many rows, and how many to skip first.
type rowCap struct {
	from, to      int // the clause's span in its level
	count, offset []*node
	top           bool
}

// limits rewrites one level's row cap into the target's form. Each
// parenthesised level is its own statement here, so a capped subquery keeps
// its cap where it was.
func (tr *translator) limits(ns []*node) []*node {
	sel := find(ns, "SELECT")
	if sel < 0 {
		return ns
	}
	c, ok := tr.readCap(ns, sel)
	if !ok {
		return ns
	}
	fetch := ns[c.from].tok.is("OFFSET")
	rewrite := tr.to == SQLServer && !c.top && !fetch ||
		tr.to != SQLServer && (c.top || fetch || commaForm(ns, c))
	if !rewrite {
		return ns
	}
	if countSelects(ns) > 1 {
		tr.note(ns[c.from], "This row cap applies to a UNION, which "+tr.to.Title()+" caps differently. Check it.")
		return ns
	}
	return tr.writeCap(ns, sel, c)
}

func commaForm(ns []*node, c rowCap) bool {
	for _, n := range ns[c.from:c.to] {
		if n.tok.is(",") {
			return true
		}
	}
	return false
}

func countSelects(ns []*node) int {
	n := 0
	for _, k := range ns {
		if k.tok.is("SELECT") {
			n++
		}
	}
	return n
}

// readCap finds the cap at this level: TOP after SELECT, or a trailing LIMIT,
// LIMIT skip, count, or OFFSET … FETCH.
func (tr *translator) readCap(ns []*node, sel int) (rowCap, bool) {
	at := nextSolid(ns, sel+1)
	if at > 0 && (ns[at].tok.is("DISTINCT") || ns[at].tok.is("ALL")) {
		at = nextSolid(ns, at+1)
	}
	if at > 0 && ns[at].tok.is("TOP") {
		e := operandAfter(ns, at+1)
		if e < 0 {
			return rowCap{}, false
		}
		if k := nextSolid(ns, e); k > 0 && (ns[k].tok.is("PERCENT") || ns[k].tok.is("WITH")) {
			tr.note(ns[at], "TOP … PERCENT and WITH TIES are SQL Server's own. Rewrite this cap.")
			return rowCap{}, false
		}
		count := trim(ns[at+1 : e])
		if len(count) == 1 && count[0].group() {
			count = trim(count[0].kids)
		}
		return rowCap{from: at, to: e, count: count, top: true}, true
	}
	for i := sel; i < len(ns); i++ {
		switch {
		case ns[i].tok.is("LIMIT"):
			return tr.readLimit(ns, i)
		case ns[i].tok.is("OFFSET"):
			return readFetch(ns, i)
		}
	}
	return rowCap{}, false
}

// readLimit reads LIMIT n [OFFSET m] and MySQL's LIMIT m, n.
func (tr *translator) readLimit(ns []*node, i int) (rowCap, bool) {
	e := operandAfter(ns, i+1)
	if e < 0 {
		return rowCap{}, false
	}
	c := rowCap{from: i, to: e, count: trim(ns[i+1 : e])}
	k := nextSolid(ns, e)
	switch {
	case k > 0 && ns[k].tok.is(","):
		e2 := operandAfter(ns, k+1)
		if e2 < 0 {
			return rowCap{}, false
		}
		c.offset, c.count, c.to = c.count, trim(ns[k+1:e2]), e2
	case k > 0 && ns[k].tok.is("OFFSET"):
		e2 := operandAfter(ns, k+1)
		if e2 < 0 {
			return rowCap{}, false
		}
		c.offset, c.to = trim(ns[k+1:e2]), e2
	case k > 0 && ns[k].tok.is("BY"):
		tr.note(ns[i], "LIMIT … BY is ClickHouse's own. Rewrite it with ROW_NUMBER() OVER (PARTITION BY …).")
		return rowCap{}, false
	}
	return c, true
}

// readFetch reads OFFSET m ROWS FETCH NEXT n ROWS ONLY.
func readFetch(ns []*node, i int) (rowCap, bool) {
	e := operandAfter(ns, i+1)
	if e < 0 {
		return rowCap{}, false
	}
	c := rowCap{from: i, to: e, offset: trim(ns[i+1 : e])}
	j := e
	for k := nextSolid(ns, j); k > 0 && solid(ns[k]); k = nextSolid(ns, j) {
		switch w := ns[k].tok.upper(); w {
		case "ROW", "ROWS", "FETCH", "NEXT", "FIRST", "ONLY":
			j = k + 1
		default:
			if c.count != nil || ns[k].tok.kind == word && keyword(w) {
				c.to = j
				return c, true
			}
			end := operandAfter(ns, k)
			if end < 0 {
				return rowCap{}, false
			}
			c.count, j = trim(ns[k:end]), end
		}
	}
	c.to = j
	return c, true
}

// writeCap removes the cap where it was and writes it where the target wants
// it.
func (tr *translator) writeCap(ns []*node, sel int, c rowCap) []*node {
	tr.change("Row caps")
	ns = splice(ns, prevSpace(ns, c.from), c.to)
	if tr.to == SQLServer && c.offset == nil {
		at := sel + 1
		if k := nextSolid(ns, at); k > 0 && (ns[k].tok.is("DISTINCT") || ns[k].tok.is("ALL")) {
			at = k + 1
		}
		return splice(ns, at, at, fill(" TOP ($1)", c.count))
	}
	var clause *node
	switch {
	case tr.to == SQLServer:
		if find(ns, "ORDER") < 0 {
			tr.note(ns[sel], "SQL Server skips rows only after an ORDER BY. Add one.")
		}
		clause = fill("\nOFFSET $1 ROWS FETCH NEXT $2 ROWS ONLY", c.offset, c.count)
	case c.offset != nil && c.count == nil:
		clause = fill("\nOFFSET $1", c.offset)
	case c.offset != nil:
		clause = fill("\nLIMIT $1 OFFSET $2", c.count, c.offset)
	default:
		clause = fill("\nLIMIT $1", c.count)
	}
	end := len(ns)
	for end > 0 && (!solid(ns[end-1]) || ns[end-1].tok.is(";")) {
		end--
	}
	return splice(ns, end, end, clause)
}
