// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Postgres's catalogue: a table's size, statistics, partitioning and indexes.

package explain

import (
	"context"
	"database/sql"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

func (postgres) tables(ctx context.Context, db *sql.DB, names []string) ([]workload.Table, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT n.nspname, c.relname, GREATEST(c.reltuples, 0)::bigint, pg_total_relation_size(c.oid),
		       COALESCE(pg_get_partkeydef(c.oid), ''),
		       (SELECT count(*) FROM pg_inherits i WHERE i.inhparent = c.oid),
		       COALESCE(s.last_analyze, s.last_autoanalyze), s.n_mod_since_analyze
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		LEFT JOIN pg_stat_all_tables s ON s.relid = c.oid
		WHERE c.relkind IN ('r', 'p') AND pg_table_is_visible(c.oid)
		  AND c.relname IN (`+marks(len(names), "$")+`)`, anys(names)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Table
	for rows.Next() {
		var t workload.Table
		var analyzed sql.NullTime
		var changed sql.NullInt64
		if err := rows.Scan(&t.Schema, &t.Name, &t.Rows, &t.Bytes, &t.PartitionKey,
			&t.Partitions, &analyzed, &changed); err != nil {
			return nil, err
		}
		if changed.Valid {
			t.Changed = &changed.Int64
		}
		if analyzed.Valid {
			at := analyzed.Time.UTC().Truncate(time.Second)
			t.Analyzed = &at
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, postgresDetail(ctx, db, out)
}

func postgresDetail(ctx context.Context, db *sql.DB, ts []workload.Table) error {
	for i := range ts {
		idx, err := postgresIndexes(ctx, db, ts[i].Schema, ts[i].Name)
		if err != nil {
			return err
		}
		ts[i].Indexes = idx
		cols, err := postgresColumns(ctx, db, ts[i].Schema, ts[i].Name)
		if err != nil {
			return err
		}
		ts[i].Columns = cols
	}
	return nil
}

func postgresIndexes(ctx context.Context, db *sql.DB, schema, table string) ([]workload.Index, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT i.relname, ix.indisunique, ix.indisprimary, a.attname
		FROM pg_index ix
		JOIN pg_class t ON t.oid = ix.indrelid
		JOIN pg_namespace n ON n.oid = t.relnamespace
		JOIN pg_class i ON i.oid = ix.indexrelid
		CROSS JOIN LATERAL unnest(ix.indkey) WITH ORDINALITY AS k(attnum, ord)
		JOIN pg_attribute a ON a.attrelid = t.oid AND a.attnum = k.attnum
		WHERE n.nspname = $1 AND t.relname = $2
		ORDER BY i.relname, k.ord`, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Index
	for rows.Next() {
		var name, col string
		var unique, primary bool
		if err := rows.Scan(&name, &unique, &primary, &col); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].Name != name {
			out = append(out, workload.Index{Name: name, Unique: unique, Primary: primary})
		}
		out[len(out)-1].Columns = append(out[len(out)-1].Columns, col)
	}
	return out, rows.Err()
}

func postgresColumns(ctx context.Context, db *sql.DB, schema, table string) ([]workload.Column, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT a.attname, format_type(a.atttypid, a.atttypmod), COALESCE(s.n_distinct, 0)
		FROM pg_attribute a
		JOIN pg_class t ON t.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = t.relnamespace
		LEFT JOIN pg_stats s ON s.schemaname = n.nspname AND s.tablename = t.relname AND s.attname = a.attname
		WHERE n.nspname = $1 AND t.relname = $2 AND a.attnum > 0 AND NOT a.attisdropped
		ORDER BY a.attnum`, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Column
	for rows.Next() {
		var c workload.Column
		if err := rows.Scan(&c.Name, &c.Type, &c.Distinct); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
