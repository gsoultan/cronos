// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// SQLite plans, from EXPLAIN QUERY PLAN, and its indexes from the pragmas.

package explain

import (
	"context"
	"database/sql"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

type sqlite struct{}

func (sqlite) plan(ctx context.Context, db *sql.DB, statement string, args []any) ([]workload.Node, []workload.Missing, error) {
	rows, err := db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+statement, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var details []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			return nil, nil, err
		}
		details = append(details, detail)
	}
	return parseSQLite(details), nil, rows.Err()
}

// parseSQLite reads "SCAN orders", "SCAN TABLE orders" (before 3.36),
// "SEARCH orders USING INDEX by_region (region=?)" and the rest, which are
// steps without a table.
func parseSQLite(details []string) []workload.Node {
	out := make([]workload.Node, 0, len(details))
	for _, d := range details {
		f := strings.Fields(d)
		n := workload.Node{Op: d}
		if len(f) >= 2 && (f[0] == "SCAN" || f[0] == "SEARCH") {
			name := f[1]
			if name == "TABLE" && len(f) >= 3 {
				name = f[2]
			}
			n.Op, n.Table, n.Full = f[0], name, f[0] == "SCAN" && !strings.Contains(d, "INDEX")
			if i := strings.Index(d, "INDEX "); i >= 0 {
				n.Index = strings.Fields(d[i+6:])[0]
			}
			if i := strings.IndexByte(d, '('); i >= 0 {
				n.Condition = strings.Trim(d[i:], "()")
			}
		}
		out = append(out, n)
	}
	return out
}

func (sqlite) tables(ctx context.Context, db *sql.DB, names []string) ([]workload.Table, error) {
	var out []workload.Table
	for _, name := range names {
		t := workload.Table{Name: name}
		rows, err := db.QueryContext(ctx, `
			SELECT il.name, il."unique", il.origin = 'pk', ii.name
			FROM pragma_index_list(?) AS il, pragma_index_info(il.name) AS ii
			ORDER BY il.name, ii.seqno`, name)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var idx, col string
			var unique, primary bool
			if err := rows.Scan(&idx, &unique, &primary, &col); err != nil {
				rows.Close()
				return nil, err
			}
			if len(t.Indexes) == 0 || t.Indexes[len(t.Indexes)-1].Name != idx {
				t.Indexes = append(t.Indexes, workload.Index{Name: idx, Unique: unique, Primary: primary})
			}
			t.Indexes[len(t.Indexes)-1].Columns = append(t.Indexes[len(t.Indexes)-1].Columns, col)
		}
		rows.Close()
		out = append(out, t)
	}
	return out, nil
}
