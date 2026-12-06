// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Quoted names and strings, written the way the target reads them.

package translate

import "strings"

// names rewrites quoted names and string literals into the target's quoting.
//
// The two are one rule because MySQL reads "x" as a string where every other
// database reads it as a name, so which one a double quote opened is decided
// by the source and how it is written back by the target.
func (tr *translator) names(ns []*node) []*node {
	for _, n := range ns {
		var want string
		switch n.tok.kind {
		case ident:
			want = tr.quoteName(n.tok.val)
		case str:
			want = tr.quoteString(n.tok.val)
		default:
			continue
		}
		if want != n.tok.text {
			n.tok.text = want
			tr.change("Quoting")
		}
	}
	return ns
}

func (tr *translator) quoteName(name string) string {
	switch tr.to {
	case MySQL:
		return "`" + strings.ReplaceAll(name, "`", "``") + "`"
	case SQLServer:
		return "[" + strings.ReplaceAll(name, "]", "]]") + "]"
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// quoteString writes a string literal. A doubled quote is understood
// everywhere; a backslash is an escape in MySQL and ClickHouse, so it is
// doubled there and nowhere else.
func (tr *translator) quoteString(val string) string {
	s := strings.ReplaceAll(val, "'", "''")
	if tr.to == MySQL || tr.to == ClickHouse {
		s = strings.ReplaceAll(s, `\`, `\\`)
	}
	if tr.to == SQLServer && !ascii(val) {
		return "N'" + s + "'"
	}
	return "'" + s + "'"
}

func ascii(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// schemas drops the source's default schema from a qualified name — public.,
// dbo., main. — which names nothing in another vendor's database. Any other
// qualifier is the author's and stays.
func (tr *translator) schemas(ns []*node) []*node {
	def := map[Database]string{Postgres: "public", SQLServer: "dbo", SQLite: "main", DuckDB: "main"}[tr.from]
	if def == "" {
		return ns
	}
	for i := 0; i+2 < len(ns); i++ {
		n := ns[i]
		name := n.tok.text
		if n.tok.kind == ident {
			name = n.tok.val
		}
		if (n.tok.kind == word || n.tok.kind == ident) && strings.EqualFold(name, def) &&
			ns[i+1].tok.is(".") && (i == 0 || !ns[i-1].tok.is(".")) &&
			(ns[i+2].tok.kind == word || ns[i+2].tok.kind == ident) {
			ns = splice(ns, i, i+2)
			tr.change("Dropped the default schema " + def)
		}
	}
	return ns
}
