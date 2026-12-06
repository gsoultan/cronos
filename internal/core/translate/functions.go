// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Functions one database names or orders differently from another.

package translate

import "strings"

// call is one function call as a rule sees it: its name in capitals, its
// arguments split at the top-level commas, its group and the node to hang a
// note on.
type call struct {
	name string
	args [][]*node
	g    *node
	at   *node
}

// rewrite turns a call into the target's form, or returns nil to leave it.
type rewrite func(tr *translator, c call) *node

// calls are the rewrites by the name a source writes. A name listed here is
// one some database spells this way; whether it needs rewriting depends on
// the target, so each rule decides that itself.
var calls map[string]rewrite

func init() {
	calls = map[string]rewrite{
		"CAST": (*translator).castCall, "CONVERT": (*translator).convertCall,
		"TRY_CAST": (*translator).castCall,
		"NOW":      (*translator).now, "GETDATE": (*translator).now, "SYSDATETIME": (*translator).now,
		"CURRENT_TIMESTAMP": (*translator).now, "LOCALTIMESTAMP": (*translator).now,
		"CURDATE": (*translator).curdate, "TODAY": (*translator).curdate, "CURRENT_DATE": (*translator).curdate,
		"IFNULL": (*translator).coalesce, "NVL": (*translator).coalesce, "ISNULL": (*translator).coalesce,
		"IF": (*translator).ifCall, "IIF": (*translator).ifCall,
		"LEN": (*translator).length, "LENGTH": (*translator).length, "CHAR_LENGTH": (*translator).length,
		"CHARACTER_LENGTH": (*translator).length, "LENGTHUTF8": (*translator).length,
		"SUBSTR": (*translator).substring, "SUBSTRING": (*translator).substring, "MID": (*translator).substring,
		"STRING_AGG": (*translator).stringAgg, "GROUP_CONCAT": (*translator).stringAgg,
		"LISTAGG": (*translator).stringAgg, "ARRAYSTRINGCONCAT": (*translator).stringAgg,
		"CHARINDEX": (*translator).position, "STRPOS": (*translator).position, "INSTR": (*translator).position,
		"LOCATE": (*translator).position, "POSITION": (*translator).position, "POSITIONUTF8": (*translator).position,
		"LOG": (*translator).logCall, "LN": (*translator).logCall,
		"COUNT": (*translator).countAll, "CEIL": (*translator).ceil, "CEILING": (*translator).ceil,
		"UNIQ": (*translator).uniq, "UNIQEXACT": (*translator).uniq,
		"COUNTIF": (*translator).aggIf, "SUMIF": (*translator).aggIf, "AVGIF": (*translator).aggIf,
		"MINIF": (*translator).aggIf, "MAXIF": (*translator).aggIf,
		"TODATE": (*translator).chCast, "TODATETIME": (*translator).chCast, "TOSTRING": (*translator).chCast,
		"TOINT32": (*translator).chCast, "TOINT64": (*translator).chCast, "TOFLOAT64": (*translator).chCast,
	}
	for k, v := range dateCalls() {
		calls[k] = v
	}
}

// functions rewrites the calls at this level that the target spells
// differently.
func (tr *translator) functions(ns []*node) []*node {
	for i := 0; i < len(ns); i++ {
		n := ns[i]
		if n.tok.kind != word || i+1 >= len(ns) || !ns[i+1].group() {
			continue
		}
		name := strings.ToUpper(n.tok.text)
		rw, ok := calls[name]
		if !ok {
			continue
		}
		g := ns[i+1]
		if out := rw(tr, call{name: name, args: args(g), g: g, at: n}); out != nil {
			out.notes = append(out.notes, n.notes...)
			ns = splice(ns, i, i+2, out)
		}
	}
	return ns
}

// renamed writes the call under another name with the same arguments, and
// records the change when the name is in fact different.
func (tr *translator) renamed(c call, name string) *node {
	if strings.EqualFold(c.name, name) {
		return nil
	}
	tr.change(strings.ToLower(c.name) + " as " + name)
	return fill(name+"($1)", c.g.kids)
}

// pick is the value for the target, or the fallback.
func (tr *translator) pick(m map[Database]string, fallback string) string {
	if v, ok := m[tr.to]; ok {
		return v
	}
	return fallback
}
