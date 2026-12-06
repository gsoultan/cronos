// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Literals and keywords the databases spell differently.

package translate

import "strings"

// literals rewrites booleans and typed date literals.
func (tr *translator) literals(ns []*node) []*node {
	for i := 0; i < len(ns); i++ {
		n := ns[i]
		if n.tok.kind != word {
			continue
		}
		switch w := n.tok.upper(); {
		case (w == "TRUE" || w == "FALSE") && tr.to == SQLServer:
			n.tok = token{kind: raw, text: map[string]string{"TRUE": "1", "FALSE": "0"}[w]}
			tr.change("Booleans as 1 and 0")
		case w == "DATE" || w == "TIMESTAMP" || w == "DATETIME":
			j := nextSolid(ns, i+1)
			if j < 0 || ns[j].tok.kind != str {
				continue
			}
			t := map[string]string{"DATE": "date"}[w]
			if t == "" {
				t = "timestamp"
			}
			ns = splice(ns, i, j+1, tr.typedLiteral(ns[j], t))
		}
	}
	return ns
}

// typedLiteral writes DATE '2024-03-01' the way the target accepts it.
func (tr *translator) typedLiteral(lit *node, t string) *node {
	switch tr.to {
	case Postgres, DuckDB, MySQL:
		return fill(strings.ToUpper(t)+" $1", []*node{lit})
	}
	tr.change("Date literals")
	return tr.cast([]*node{lit}, t, lit)
}

// keywords rewrites the clauses that are one database's own.
func (tr *translator) keywords(ns []*node) []*node {
	for i := 0; i < len(ns); i++ {
		n := ns[i]
		switch w := n.tok.upper(); {
		case n.tok.kind != word && !n.tok.is("~") && !n.tok.is("~*"):
		case w == "ILIKE" && !tr.to.postgresLike() && tr.to != ClickHouse:
			n.tok.text = "LIKE"
			tr.change("ILIKE as LIKE, which ignores case under " + tr.to.Title() + "'s default collation")
		case w == "LIKE" && (tr.from == MySQL || tr.from == SQLServer) && (tr.to.postgresLike() || tr.to == ClickHouse):
			n.tok.text = "ILIKE"
			tr.change("LIKE as ILIKE: " + tr.from.Title() + "'s LIKE ignores case, " + tr.to.Title() + "'s does not")
		case w == "LIKE" && (tr.to == MySQL || tr.to == SQLServer) && tr.from != MySQL && tr.from != SQLServer:
			tr.note(n, "LIKE ignores case under "+tr.to.Title()+"'s default collation, and did not in "+tr.from.Title()+". Check the matches.")
		case w == "CURRENT_DATE" && (tr.to == SQLServer || tr.to == ClickHouse) && !callAt(ns, i):
			ns[i] = tr.today()
		case w == "CURRENT_TIMESTAMP" && tr.to == ClickHouse && !callAt(ns, i):
			ns[i] = fill("now()")
			tr.change("The current time")
		case w == "FINAL" && tr.from == ClickHouse:
			ns = splice(ns, prevSpace(ns, i), i+1)
			i--
			tr.change("Dropped FINAL, which only ClickHouse has")
		case w == "WITH" && tr.from == SQLServer:
			ns = tr.tableHint(ns, i)
		default:
			ns = tr.noteClause(ns, i)
		}
	}
	return ns
}

// callAt reports whether the word at i is called, as in CURRENT_DATE().
func callAt(ns []*node, i int) bool { return i+1 < len(ns) && ns[i+1].group() }

// prevSpace widens a removal at i to take the spacing before it.
func prevSpace(ns []*node, i int) int {
	if i > 0 && ns[i-1].tok.kind == space {
		return i - 1
	}
	return i
}

func (tr *translator) today() *node {
	tr.change("The current date")
	return map[Database]*node{SQLServer: fill("CAST(GETDATE() AS date)"), ClickHouse: fill("today()")}[tr.to]
}

// tableHint drops SQL Server's WITH (NOLOCK) and its kin, which steer its own
// locking and mean nothing — or a syntax error — anywhere else.
func (tr *translator) tableHint(ns []*node, i int) []*node {
	j := nextSolid(ns, i+1)
	if j < 0 || !ns[j].group() {
		return ns
	}
	k := nextSolid(ns[j].kids, 0)
	if k < 0 {
		return ns
	}
	switch ns[j].kids[k].tok.upper() {
	case "NOLOCK", "READUNCOMMITTED", "HOLDLOCK", "ROWLOCK", "UPDLOCK", "TABLOCK", "INDEX", "NOEXPAND":
		tr.change("Dropped SQL Server's table hints")
		return splice(ns, prevSpace(ns, i), j+1)
	}
	return ns
}

// noteClause leaves alone, and says so, what has no equivalent to write.
func (tr *translator) noteClause(ns []*node, i int) []*node {
	n := ns[i]
	switch w := n.tok.upper(); {
	case w == "DISTINCT" && tr.from.postgresLike() && tr.to != ClickHouse && !tr.to.postgresLike():
		if j := nextSolid(ns, i+1); j > 0 && ns[j].tok.upper() == "ON" {
			tr.note(n, "DISTINCT ON has no "+tr.to.Title()+" equivalent. Rewrite it with ROW_NUMBER() OVER (PARTITION BY …).")
		}
	case w == "FULL" && tr.to == MySQL:
		tr.note(n, "MySQL has no FULL JOIN. Rewrite it as a LEFT JOIN UNION a RIGHT JOIN.")
	case w == "SETTINGS" && tr.from == ClickHouse:
		tr.note(n, "SETTINGS is ClickHouse's own. Remove it.")
	case (w == "~" || w == "~*") && tr.from.postgresLike() && !tr.to.postgresLike():
		tr.note(n, "Regular-expression matching is spelled differently in "+tr.to.Title()+": "+regexHint[tr.to]+".")
	}
	return ns
}

var regexHint = map[Database]string{
	MySQL: "a REGEXP b", ClickHouse: "match(a, b)", SQLServer: "it has no regular expressions before 2025",
	SQLite: "a REGEXP b, where the driver provides it",
}
