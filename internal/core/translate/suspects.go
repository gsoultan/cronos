// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Functions that belong to one database, with no rule to carry them across.

package translate

import (
	"strings"
	"unicode"
)

// own are the functions each database has and others mostly do not, that
// translation has no rule for. Meeting one is a note, not a guess: a
// rewrite of to_char's format letters that is wrong in one letter prints a
// wrong date nobody reads as an error.
var own = map[Database][]string{
	Postgres: {"TO_CHAR", "TO_DATE", "TO_TIMESTAMP", "AGE", "GENERATE_SERIES", "ARRAY_AGG", "UNNEST",
		"REGEXP_REPLACE", "REGEXP_MATCHES", "SPLIT_PART", "MAKE_DATE", "INITCAP", "STRING_TO_ARRAY",
		"ARRAY_TO_STRING", "PERCENTILE_CONT", "PERCENTILE_DISC", "MODE", "BOOL_AND", "BOOL_OR", "EVERY",
		"JUSTIFY_DAYS", "TO_NUMBER"},
	MySQL: {"STR_TO_DATE", "FROM_UNIXTIME", "UNIX_TIMESTAMP", "FIND_IN_SET", "FIELD", "ELT", "LAST_DAY",
		"WEEKDAY", "DAYOFWEEK", "DAYOFYEAR", "WEEKOFYEAR", "WEEK", "JSON_EXTRACT", "PERIOD_DIFF",
		"MAKEDATE", "SEC_TO_TIME", "TIME_TO_SEC", "CURTIME", "FORMAT"},
	SQLServer: {"FORMAT", "DATENAME", "EOMONTH", "STRING_SPLIT", "STUFF", "REPLICATE", "TRY_CONVERT",
		"ISNUMERIC", "NEWID", "QUOTENAME", "DATETIMEFROMPARTS", "SWITCHOFFSET", "TODATETIMEOFFSET"},
	SQLite: {"JULIANDAY", "DATETIME", "TIME", "PRINTF", "UNIXEPOCH"},
	DuckDB: {"EPOCH_MS", "STRPTIME", "LIST_AGG", "LIST", "STRUCT_PACK", "TIME_BUCKET", "TO_CHAR", "AGE",
		"GENERATE_SERIES", "ARRAY_AGG", "UNNEST", "REGEXP_REPLACE", "SPLIT_PART"},
}

// suspects notes the calls at this level that belong to the source database
// and that no rule rewrote.
func (tr *translator) suspects(ns []*node) []*node {
	for i, n := range ns {
		if n.tok.kind != word || i+1 >= len(ns) || !ns[i+1].group() {
			continue
		}
		if tr.foreign(n.tok.text) {
			tr.note(n, n.tok.text+" is "+tr.from.Title()+"'s own and has no rule here. Check "+tr.to.Title()+" has it, or rewrite it.")
		}
	}
	return ns
}

func (tr *translator) foreign(name string) bool {
	up := strings.ToUpper(name)
	for _, f := range own[tr.from] {
		if f == up {
			return true
		}
	}
	if tr.from != ClickHouse {
		return false
	}
	// ClickHouse names its own functions in camelCase — toYYYYMM, argMax,
	// groupArray, quantileExact — and the standard ones in lower case.
	for _, r := range name[1:] {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return up == "ANY" || up == "ANYLAST" || up == "QUANTILE" || up == "UNIQ" || up == "ARGMAX"
}
