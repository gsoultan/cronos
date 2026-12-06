// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The reviewed migration script that partitions a table, per database.

package advice

import (
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// partitionScript is the migration that partitions t by month of col on
// driver, with what to know. Never applied in one go: it is a plan to review.
func partitionScript(driver string, t workload.Table, col, typ string) (Fix, bool) {
	switch driver {
	case "postgres", "pgx":
		return postgresPartition(t, col), true
	case "mysql":
		return mysqlPartition(t, col), true
	case "sqlserver", "mssql":
		return sqlserverPartition(t, col, typ), true
	case "clickhouse":
		return clickhousePartition(t, col), true
	}
	return Fix{}, false
}

func primaryKey(t workload.Table) []string {
	for _, ix := range t.Indexes {
		if ix.Primary {
			return ix.Columns
		}
	}
	return nil
}

func lines(l ...string) string { return strings.Join(l, "\n") }

func postgresPartition(t workload.Table, col string) Fix {
	q := func(s string) string { return quote("postgres", s) }
	tbl, part, c := qualified("postgres", t.Schema, t.Name), q(t.Name+"_partitioned"), q(col)
	key := append(primaryKey(t), col)
	return Fix{SQL: lines(
		"-- 1. A partitioned copy. Its primary key has to include "+col+".",
		"CREATE TABLE "+part+" (LIKE "+tbl+" INCLUDING DEFAULTS INCLUDING GENERATED) PARTITION BY RANGE ("+c+");",
		"ALTER TABLE "+part+" ADD PRIMARY KEY ("+quoteAll("postgres", dedupe(key))+");",
		"-- 2. One partition per month the data covers, and a default for anything outside them:",
		"CREATE TABLE "+q(t.Name+"_p2026_01")+" PARTITION OF "+part+" FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');",
		"CREATE TABLE "+q(t.Name+"_default")+" PARTITION OF "+part+" DEFAULT;",
		"-- 3. Copy in batches, newest month first, so recent reports are right soonest:",
		"INSERT INTO "+part+" SELECT * FROM "+tbl+" WHERE "+c+" >= '2026-01-01' AND "+c+" < '2026-02-01';",
		"-- 4. Recreate the other indexes on the copy, catch up the last batch in a quiet window, then swap:",
		"BEGIN; ALTER TABLE "+tbl+" RENAME TO "+q(t.Name+"_old")+"; ALTER TABLE "+part+" RENAME TO "+q(t.Name)+"; COMMIT;"),
		Notes: []string{"Every primary and unique key must include the partition column.",
			"Create next month's partition ahead of time — pg_partman, or a scheduled job — or rows land in the default partition.",
			"The months shown are an example: create one for each month the table holds."}}
}

func mysqlPartition(t workload.Table, col string) Fix {
	c := quote("mysql", col)
	return Fix{SQL: lines(
		"ALTER TABLE "+qualified("mysql", t.Schema, t.Name)+" PARTITION BY RANGE (TO_DAYS("+c+")) (",
		"  PARTITION p2026_01 VALUES LESS THAN (TO_DAYS('2026-02-01')),",
		"  PARTITION p2026_02 VALUES LESS THAN (TO_DAYS('2026-03-01')),",
		"  PARTITION pfuture VALUES LESS THAN MAXVALUE",
		");"),
		Notes: []string{"Every unique key, the primary key included, must contain " + col + ", and a partitioned table cannot have foreign keys.",
			"This ALTER copies the table and blocks writes while it does: run it with pt-online-schema-change or gh-ost.",
			"Split pfuture into a new month before each month starts (REORGANIZE PARTITION)."}}
}

func sqlserverPartition(t workload.Table, col, typ string) Fix {
	pf, ps := quote("sqlserver", "pf_"+t.Name+"_month"), quote("sqlserver", "ps_"+t.Name+"_month")
	pk := primaryKey(t)
	return Fix{SQL: lines(
		"CREATE PARTITION FUNCTION "+pf+" ("+typ+") AS RANGE RIGHT FOR VALUES ('2026-01-01', '2026-02-01', '2026-03-01');",
		"CREATE PARTITION SCHEME "+ps+" AS PARTITION "+pf+" ALL TO ([PRIMARY]);",
		"-- Rebuild the clustered index on the scheme; it must include "+col+":",
		"CREATE UNIQUE CLUSTERED INDEX "+quote("sqlserver", indexName(t.Name, "pk"))+" ON "+qualified("sqlserver", t.Schema, t.Name)+
			" ("+quoteAll("sqlserver", dedupe(append(pk, col)))+") WITH (DROP_EXISTING = ON, ONLINE = ON) ON "+ps+"("+quote("sqlserver", col)+");"),
		Notes: []string{"Rebuilding the clustered index rewrites the table. ONLINE = ON needs Enterprise, Developer or Azure SQL.",
			"For reports that scan and sum, a clustered columnstore index may serve better than partitions: it compresses and skips by segment.",
			"Add next month's boundary ahead of time with ALTER PARTITION FUNCTION … SPLIT RANGE."}}
}

func clickhousePartition(t workload.Table, col string) Fix {
	tbl, next := qualified("clickhouse", t.Schema, t.Name), quote("clickhouse", t.Name+"_partitioned")
	order := "tuple()"
	if t.SortKey != "" {
		order = "(" + t.SortKey + ")"
	}
	return Fix{SQL: lines(
		"CREATE TABLE "+next+" AS "+tbl,
		"  ENGINE = MergeTree PARTITION BY toYYYYMM("+quote("clickhouse", col)+") ORDER BY "+order+";",
		"INSERT INTO "+next+" SELECT * FROM "+tbl+";",
		"EXCHANGE TABLES "+tbl+" AND "+next+";"),
		Notes: []string{"Keep the sort key as it is: the partition only lets a date range skip whole months.",
			"Monthly is coarse on purpose: thousands of small partitions make every insert and merge slower.",
			"Writes made during the copy have to be copied again before the exchange."}}
}

func dedupe(cols []string) []string {
	var out []string
	for _, c := range cols {
		if !contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}
