// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Measure gathers, in one scan, the numbers Tune chooses indexes by.

package tablecopy

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// lengthOf is each source's function for a text value's length in characters.
var lengthOf = map[translate.Database]string{translate.Postgres: "length", translate.MySQL: "CHAR_LENGTH",
	translate.SQLServer: "LEN", translate.ClickHouse: "lengthUTF8", translate.SQLite: "length", translate.DuckDB: "length"}

// Measure counts t's rows, the distinct values of the columns named, the
// longest value of each text column, and the range of date: one aggregate
// the source runs itself, so only a row of numbers crosses the wire.
func Measure(ctx context.Context, db *sql.DB, from translate.Database, table string, t tables.Table,
	distinct []string, date string) (tables.Stats, error) {
	st := tables.Stats{Distinct: map[string]int64{}, Longest: map[string]int{}}
	sel := []string{"COUNT(*)"}
	for _, c := range distinct {
		sel = append(sel, countDistinct(from, tables.Quote(from, c)))
	}
	var texts []string
	for _, c := range t.Columns {
		if c.Kind == tables.Text {
			texts = append(texts, c.Name)
			sel = append(sel, "COALESCE(MAX("+lengthOf[from]+"("+tables.Quote(from, c.Name)+")), 0)")
		}
	}
	if date != "" {
		sel = append(sel, "MIN("+tables.Quote(from, date)+")", "MAX("+tables.Quote(from, date)+")")
	}
	n := make([]int64, 1+len(distinct)+len(texts))
	dest := make([]any, 0, len(sel))
	for i := range n {
		dest = append(dest, &n[i])
	}
	var lo, hi any
	if date != "" {
		dest = append(dest, &lo, &hi)
	}
	fin, err := final(ctx, Side{DB: db, Database: from, Table: table})
	if err != nil {
		return st, fmt.Errorf("tablecopy: measure %s: %w", table, err)
	}
	q := "SELECT " + strings.Join(sel, ", ") + " FROM " + source(from, table) + fin
	if err := db.QueryRowContext(ctx, q).Scan(dest...); err != nil {
		return st, fmt.Errorf("tablecopy: measure %s: %w", table, err)
	}
	st.Rows = n[0]
	for i, c := range distinct {
		st.Distinct[c] = n[1+i]
	}
	for i, c := range texts {
		st.Longest[c] = int(n[1+len(distinct)+i])
	}
	st.Earliest, _ = toTime(lo)
	st.Latest, _ = toTime(hi)
	return st, nil
}

// countDistinct is exact everywhere but ClickHouse, whose uniq estimates
// within a few percent for a fraction of the memory — plenty to order a sort
// key by.
func countDistinct(from translate.Database, col string) string {
	if from == translate.ClickHouse {
		return "toInt64(uniq(" + col + "))"
	}
	if from == translate.SQLServer {
		return "CAST(COUNT_BIG(DISTINCT " + col + ") AS bigint)"
	}
	return "COUNT(DISTINCT " + col + ")"
}

// source quotes schema.name the source's way.
func source(from translate.Database, table string) string {
	schema, name := split(table)
	if schema == "" {
		return tables.Quote(from, name)
	}
	return tables.Quote(from, schema) + "." + tables.Quote(from, name)
}
