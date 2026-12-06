// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// SQL Server's catalogue: row counts, size, partitions and indexes from sys views.

package explain

import (
	"context"
	"database/sql"

	"github.com/gsoultan/cronos/internal/core/workload"
)

func (sqlserver) tables(ctx context.Context, db *sql.DB, names []string) ([]workload.Table, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT s.name, t.name,
		       CAST(COALESCE(SUM(CASE WHEN ps.index_id IN (0, 1) THEN ps.row_count END), 0) AS BIGINT),
		       CAST(COALESCE(SUM(ps.used_page_count), 0) * 8192 AS BIGINT),
		       CAST(COUNT(DISTINCT CASE WHEN ps.index_id IN (0, 1) THEN ps.partition_number END) AS BIGINT)
		FROM sys.tables t
		JOIN sys.schemas s ON s.schema_id = t.schema_id
		LEFT JOIN sys.dm_db_partition_stats ps ON ps.object_id = t.object_id
		WHERE t.name IN (`+marks(len(names), "@p")+`)
		GROUP BY s.name, t.name`, anys(names)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Table
	for rows.Next() {
		var t workload.Table
		if err := rows.Scan(&t.Schema, &t.Name, &t.Rows, &t.Bytes, &t.Partitions); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Indexes, err = sqlserverIndexes(ctx, db, out[i].Schema, out[i].Name); err != nil {
			return nil, err
		}
		if out[i].Columns, err = sqlserverColumns(ctx, db, out[i].Schema, out[i].Name); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func sqlserverIndexes(ctx context.Context, db *sql.DB, schema, table string) ([]workload.Index, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT i.name, i.is_unique, i.is_primary_key, c.name
		FROM sys.indexes i
		JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id AND ic.is_included_column = 0
		JOIN sys.columns c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
		JOIN sys.tables t ON t.object_id = i.object_id
		JOIN sys.schemas s ON s.schema_id = t.schema_id
		WHERE s.name = @p1 AND t.name = @p2 AND i.name IS NOT NULL
		ORDER BY i.name, ic.key_ordinal`, schema, table)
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

// sqlserverColumns are a table's columns and their types.
func sqlserverColumns(ctx context.Context, db *sql.DB, schema, table string) ([]workload.Column, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT c.name, ty.name
		FROM sys.columns c
		JOIN sys.types ty ON ty.user_type_id = c.user_type_id
		JOIN sys.tables t ON t.object_id = c.object_id
		JOIN sys.schemas s ON s.schema_id = t.schema_id
		WHERE s.name = @p1 AND t.name = @p2
		ORDER BY c.column_id`, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Column
	for rows.Next() {
		var c workload.Column
		if err := rows.Scan(&c.Name, &c.Type); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
