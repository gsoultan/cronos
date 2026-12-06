// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// UsesOf resolves what a statement does with columns to one table's columns.

package tables

import (
	"strings"

	"github.com/gsoultan/cronos/internal/core/translate"
)

// UsesOf picks out of u what the statement does with table's columns: those
// qualified by its name or alias, and the unqualified ones when it is the only
// table the statement reads. table is matched without its schema, so a
// statement reading sales.orders counts for orders.
func UsesOf(u translate.Usage, table string) []Use {
	names := map[string]bool{}
	for _, r := range u.Tables {
		if strings.EqualFold(bare(r.Name), bare(table)) {
			names[strings.ToLower(bare(r.Name))] = true
			if r.Alias != "" {
				names[strings.ToLower(r.Alias)] = true
			}
		}
	}
	if len(names) == 0 {
		return nil
	}
	only := len(u.Tables) == 1
	var out []Use
	for _, c := range u.Columns {
		if c.Qualifier == "" && only || names[strings.ToLower(bare(c.Qualifier))] {
			out = append(out, Use{Column: c.Name, Role: c.Role})
		}
	}
	return out
}

func bare(name string) string {
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		return name[i+1:]
	}
	return name
}
