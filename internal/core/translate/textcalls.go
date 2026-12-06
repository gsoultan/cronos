// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Rewrites for string functions, logarithms and rounding.

package translate

import "strings"

// length writes a string's length in characters under the target's name.
//
// MySQL's and ClickHouse's LENGTH count bytes, everyone else's characters; a
// name with no accented letters reads the same either way, and one with them
// is where the source was arguably wrong, so the target counts characters and
// a note says so.
func (tr *translator) length(c call) *node {
	if len(c.args) != 1 {
		return nil
	}
	if c.name == "LENGTH" && (tr.from == MySQL || tr.from == ClickHouse) {
		tr.note(c.at, "LENGTH counts bytes in "+tr.from.Title()+". It now counts characters, which differs for accented letters.")
	}
	return tr.renamed(c, tr.pick(map[Database]string{SQLServer: "LEN", SQLite: "length", ClickHouse: "lengthUTF8"}, "char_length"))
}

func (tr *translator) substring(c call) *node {
	for _, k := range c.g.kids {
		if k.tok.is("FROM") {
			if tr.to.postgresLike() || tr.to == MySQL {
				return nil
			}
			tr.note(c.at, "SUBSTRING(x FROM a FOR b) is not read by "+tr.to.Title()+". Write it as SUBSTRING(x, a, b).")
			return nil
		}
	}
	if tr.to == SQLServer && len(c.args) == 2 {
		tr.change("SUBSTRING with a length")
		return fill("SUBSTRING($1, $2, 2147483647)", c.args...)
	}
	return tr.renamed(c, tr.pick(map[Database]string{SQLite: "substr", SQLServer: "SUBSTRING"}, "substring"))
}

// position finds one string in another. The argument order is the whole
// difference: CHARINDEX and LOCATE take the needle first, the rest the
// haystack, and POSITION spells it with IN.
func (tr *translator) position(c call) *node {
	hay, needle, ok := positionArgs(c)
	if !ok {
		return nil
	}
	want := tr.pick(map[Database]string{SQLServer: "CHARINDEX", MySQL: "LOCATE", ClickHouse: "positionUTF8",
		SQLite: "instr"}, "strpos")
	if strings.EqualFold(want, c.name) {
		return nil
	}
	tr.change(strings.ToLower(c.name) + " as " + want)
	if (tr.from == MySQL || tr.from == SQLServer) && tr.to != MySQL && tr.to != SQLServer {
		// Their default collations ignore case, so 'a' is found in 'Ana'.
		tr.change("Searches in strings that ignore case, as " + tr.from.Title() + "'s do")
		if want == "positionUTF8" {
			return fill("positionCaseInsensitiveUTF8($1, $2)", hay, needle)
		}
		return fill(want+"(lower($1), lower($2))", hay, needle)
	}
	if (tr.to == SQLServer || tr.to == MySQL) && tr.from != MySQL && tr.from != SQLServer {
		// The other way round: their default collations would find 'a' in
		// 'Ana', where the source did not.
		tr.change("Searches in strings that keep case, as " + tr.from.Title() + "'s do")
		if want == "CHARINDEX" {
			return fill("CHARINDEX($1 COLLATE Latin1_General_100_CS_AS, $2)", needle, hay)
		}
		return fill("LOCATE($1, $2 COLLATE utf8mb4_bin)", needle, hay)
	}
	if want == "CHARINDEX" || want == "LOCATE" {
		return fill(want+"($1, $2)", needle, hay)
	}
	return fill(want+"($1, $2)", hay, needle)
}

func positionArgs(c call) (hay, needle []*node, ok bool) {
	if c.name == "POSITION" {
		for i, k := range c.g.kids {
			if k.tok.is("IN") {
				return trim(c.g.kids[i+1:]), trim(c.g.kids[:i]), true
			}
		}
	}
	if len(c.args) != 2 {
		return nil, nil, false // a start position: rare, and spelled differently by each
	}
	switch c.name {
	case "CHARINDEX", "LOCATE":
		return c.args[1], c.args[0], true
	}
	return c.args[0], c.args[1], true
}

// logCall keeps a logarithm's base. LOG(x) is natural in SQL Server, MySQL
// and ClickHouse, and base 10 in Postgres, SQLite and DuckDB — the same name
// for a number a factor of 2.3 apart.
func (tr *translator) logCall(c call) *node {
	if len(c.args) != 1 {
		return nil
	}
	natural := c.name == "LN" || tr.from == SQLServer || tr.from == MySQL || tr.from == ClickHouse
	if natural {
		return tr.renamed(c, tr.pick(map[Database]string{SQLServer: "LOG", ClickHouse: "log"}, "ln"))
	}
	return tr.renamed(c, tr.pick(map[Database]string{SQLServer: "LOG10"}, "log10"))
}

func (tr *translator) ceil(c call) *node {
	if tr.to == SQLServer {
		return tr.renamed(c, "CEILING")
	}
	return nil
}

// stringAgg joins a group's values into one string: STRING_AGG, GROUP_CONCAT,
// LISTAGG and ClickHouse's arrayStringConcat(groupArray(x), sep).
func (tr *translator) stringAgg(c call) *node {
	if tr.from.postgresLike() && tr.to.postgresLike() {
		return nil
	}
	a, ok := tr.readAgg(c)
	if !ok {
		return nil
	}
	return tr.writeAgg(c, a)
}
