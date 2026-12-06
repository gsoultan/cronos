// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// MySQL's catalogue, from information_schema: size, engine, partitions, indexes.

package explain

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

func (mysql) tables(ctx context.Context, db *sql.DB, names []string) ([]workload.Table, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT t.TABLE_SCHEMA, t.TABLE_NAME, COALESCE(t.TABLE_ROWS, 0),
		       COALESCE(t.DATA_LENGTH, 0) + COALESCE(t.INDEX_LENGTH, 0), COALESCE(t.ENGINE, ''),
		       (SELECT COUNT(*) FROM information_schema.PARTITIONS p
		         WHERE p.TABLE_SCHEMA = t.TABLE_SCHEMA AND p.TABLE_NAME = t.TABLE_NAME
		           AND p.PARTITION_NAME IS NOT NULL),
		       COALESCE((SELECT MAX(p.PARTITION_EXPRESSION) FROM information_schema.PARTITIONS p
		         WHERE p.TABLE_SCHEMA = t.TABLE_SCHEMA AND p.TABLE_NAME = t.TABLE_NAME), ''),
		       UNIX_TIMESTAMP(t.UPDATE_TIME)
		FROM information_schema.TABLES t
		WHERE t.TABLE_SCHEMA = DATABASE() AND t.TABLE_NAME IN (`+marks(len(names), "?")+`)`, anys(names)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Table
	for rows.Next() {
		var t workload.Table
		var written sql.NullInt64
		if err := rows.Scan(&t.Schema, &t.Name, &t.Rows, &t.Bytes, &t.Engine,
			&t.Partitions, &t.PartitionKey, &written); err != nil {
			return nil, err
		}
		if written.Valid {
			at := time.Unix(written.Int64, 0).UTC()
			t.Written = &at
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Indexes, err = mysqlIndexes(ctx, db, out[i].Schema, out[i].Name); err != nil {
			return nil, err
		}
		if out[i].Columns, err = mysqlColumns(ctx, db, out[i].Schema, out[i].Name); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func mysqlIndexes(ctx context.Context, db *sql.DB, schema, table string) ([]workload.Index, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT INDEX_NAME, NON_UNIQUE, COLUMN_NAME
		FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND COLUMN_NAME IS NOT NULL
		ORDER BY INDEX_NAME, SEQ_IN_INDEX`, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Index
	for rows.Next() {
		var name, col string
		var nonUnique int
		if err := rows.Scan(&name, &nonUnique, &col); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].Name != name {
			out = append(out, workload.Index{Name: name, Unique: nonUnique == 0,
				Primary: strings.EqualFold(name, "PRIMARY")})
		}
		out[len(out)-1].Columns = append(out[len(out)-1].Columns, col)
	}
	return out, rows.Err()
}

func mysqlColumns(ctx context.Context, db *sql.DB, schema, table string) ([]workload.Column, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION`, schema, table)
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
