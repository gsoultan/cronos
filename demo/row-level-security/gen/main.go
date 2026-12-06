// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Writes the row-level security sample's seed, once per database it runs on.

/*
gen writes demo/row-level-security/seed/<database>.sql.

The data is defined once, here, and written six times because six databases
disagree about what a column type is called and how a table is declared. They
agree about everything the sample's queries do with it — joins, IN, OR,
comparing strings — which is the point of the sample: the rules that decide who
sees which rows live in ordinary tables, and need nothing a database does not
already have. No recursive query, no stored procedure, no vendor's own
row-security feature.

The hierarchy is stored as a closure table, every (ancestor, descendant) pair
written out, rather than computed with WITH RECURSIVE at query time. ClickHouse
cannot recurse and MySQL only learned to in 8.0; a closure table is a plain
join in every one of them, and it is the shape an HR system that already knows
its org chart can export nightly.

	go run ./demo/row-level-security/gen

Deterministic: the same program writes the same bytes, so a diff of the seed is
a diff of the data.
*/
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

func main() {
	_, self, _, _ := runtime.Caller(0)
	out := filepath.Join(filepath.Dir(self), "..", "seed")
	tables := model()
	for _, d := range dialects {
		path := filepath.Join(out, d.name+".sql")
		if err := os.WriteFile(path, []byte(render(d, tables)), 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", path)
	}
}
