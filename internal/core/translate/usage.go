// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Usage is which tables a statement reads and what it does with their
// columns.

package translate

import "strings"

// Usage is which tables a statement reads and what it does with their
// columns: the evidence an index is chosen from, so that a copied table is
// indexed for the reports that will read it rather than for a guess.
type Usage struct {
	Tables  []TableRef  `json:"tables"`
	Columns []ColumnRef `json:"columns"`
	aliases map[string]bool
}

// Read finds what sql, written for db, reads and how.
func Read(sql string, db Database) (Usage, error) {
	toks, err := lex(sql, db)
	if err != nil {
		return Usage{}, err
	}
	ns, err := tree(toks)
	if err != nil {
		return Usage{}, err
	}
	var u Usage
	u.walk(ns, "", Selected)
	u.dropAliases()
	return u, nil
}

// dropAliases removes the names GROUP BY and ORDER BY use that are the
// select list's aliases, not columns.
func (u *Usage) dropAliases() {
	kept := u.Columns[:0]
	for _, c := range u.Columns {
		if c.Qualifier != "" || !u.aliases[strings.ToLower(c.Name)] || c.Role != Grouped && c.Role != Ordered {
			kept = append(kept, c)
		}
	}
	u.Columns = kept
}

// clauses are the words that change what a column in them is doing.
var clauses = map[string]Role{"SELECT": Selected, "WHERE": Filtered, "HAVING": Filtered,
	"ON": Joined, "GROUP": Grouped, "ORDER": Ordered, "FROM": Selected, "JOIN": Selected}

// walk reads one level. clause is the clause the level sits in and inner the
// role a surrounding call gives everything inside it.
func (u *Usage) walk(ns []*node, clause string, inner Role) {
	for _, s := range tablesAt(ns) {
		u.Tables = append(u.Tables, TableRef{Name: s.name, Alias: s.alias})
	}
	skip := map[int]bool{}
	for _, s := range tablesAt(ns) {
		for i := s.start; i < s.end; i++ {
			skip[i] = true
		}
	}
	for i := 0; i < len(ns); i++ {
		n := ns[i]
		if n.tok.kind == word {
			if _, ok := clauses[n.tok.upper()]; ok {
				clause = n.tok.upper()
				continue
			}
		}
		if n.group() {
			u.walk(n.kids, clause, u.callRole(ns, i, inner))
			continue
		}
		if skip[i] || !nameNode(n) || keyword(n.tok.upper()) || i+1 < len(ns) && ns[i+1].group() {
			continue
		}
		i = u.column(ns, i, clause, inner)
	}
}

// callRole is the role a group's contents take: an aggregate's arguments are
// measured, a date function's are bucketed, and a plain group keeps the
// role around it. A subquery starts over.
func (u *Usage) callRole(ns []*node, i int, inner Role) Role {
	if i == 0 || ns[i-1].tok.kind != word {
		return inner
	}
	name := strings.ToUpper(ns[i-1].tok.text)
	switch {
	case aggregates[name] || strings.HasSuffix(name, "IF") && len(name) > 2:
		return Measured
	case dateFuncs[name] || strings.HasPrefix(name, "TOSTARTOF"):
		return Bucketed
	}
	return inner
}

var aggregates = map[string]bool{"SUM": true, "AVG": true, "MIN": true, "MAX": true, "COUNT": true,
	"UNIQ": true, "UNIQEXACT": true}

var dateFuncs = map[string]bool{"DATE_TRUNC": true, "DATETRUNC": true, "DATE_FORMAT": true, "STRFTIME": true,
	"EXTRACT": true, "DATE_PART": true, "DATEPART": true, "YEAR": true, "MONTH": true, "TOMONDAY": true,
	"TOYEAR": true, "TOMONTH": true, "DATE": true, "DATEFROMPARTS": true}

// column records the (dotted) name at i and returns the index of its last
// part.
func (u *Usage) column(ns []*node, i int, clause string, inner Role) int {
	parts := []string{nameOf(ns[i])}
	for i+2 < len(ns) && ns[i+1].tok.is(".") && nameNode(ns[i+2]) {
		i += 2
		parts = append(parts, nameOf(ns[i]))
	}
	if p := prevSolid(ns, i-2*(len(parts)-1)-1); p >= 0 && ns[p].tok.is("AS") {
		if u.aliases == nil {
			u.aliases = map[string]bool{}
		}
		u.aliases[strings.ToLower(parts[0])] = true
		return i // an alias or a type name, not a column
	}
	ref := ColumnRef{Name: parts[len(parts)-1], Role: inner}
	if len(parts) > 1 {
		ref.Qualifier = parts[len(parts)-2]
	}
	if inner == Selected || inner == Filtered {
		ref.Role = roleIn(ns, i, clause)
	}
	u.Columns = append(u.Columns, ref)
	return i
}

// roleIn is what the clause, and the operator beside the column, make it.
func roleIn(ns []*node, i int, clause string) Role {
	r := clauses[clause]
	if r != Filtered {
		return r
	}
	for _, k := range []int{nextSolid(ns, i+1), prevSolid(ns, i-1)} {
		if k < 0 {
			continue
		}
		switch ns[k].tok.upper() {
		case "<", ">", "<=", ">=", "BETWEEN":
			return Ranged
		}
	}
	return Filtered
}
