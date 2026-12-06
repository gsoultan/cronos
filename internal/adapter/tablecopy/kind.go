// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reads a declared type as the kind of value a column holds.

package tablecopy

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

var precision = regexp.MustCompile(`\((\d+)\s*(?:,\s*(\d+))?\)`)

// kindOf reads a declared type. Unknown types — json, uuid, arrays — are
// copied as text, which every target can hold and a report can still show.
func kindOf(from translate.Database, declared string, p, s int) (tables.Kind, int, int) {
	t := strings.ToLower(declared)
	for _, wrap := range []string{"nullable(", "lowcardinality("} {
		for strings.HasPrefix(t, wrap) {
			t = strings.TrimSuffix(strings.TrimPrefix(t, wrap), ")")
		}
	}
	if m := precision.FindStringSubmatch(t); m != nil && (strings.HasPrefix(t, "decimal") || strings.HasPrefix(t, "numeric")) {
		p, _ = strconv.Atoi(m[1])
		s, _ = strconv.Atoi(m[2])
	}
	base := strings.TrimSpace(precision.ReplaceAllString(t, ""))
	switch {
	case base == "tinyint" && strings.Contains(t, "(1)"), base == "bit", base == "bool", base == "boolean":
		return tables.Bool, 0, 0
	case strings.HasPrefix(base, "decimal") || strings.HasPrefix(base, "numeric") || base == "money" || base == "smallmoney":
		return tables.Decimal, p, s
	case strings.Contains(base, "bigint") || base == "int64" || base == "uint32" || base == "int8" && from == translate.Postgres:
		return tables.BigInt, 0, 0
	case strings.Contains(base, "uint64") || strings.Contains(base, "int128") || strings.Contains(base, "int256"):
		return tables.Decimal, 38, 0
	case strings.Contains(base, "int") || base == "serial" || base == "year":
		return tables.Int, 0, 0
	case strings.Contains(base, "float") || strings.Contains(base, "double") || base == "real":
		return tables.Float, 0, 0
	case base == "date" || base == "date32":
		return tables.Date, 0, 0
	case strings.Contains(base, "time") || strings.Contains(base, "datetime"):
		return tables.Timestamp, 0, 0
	case strings.Contains(base, "blob") || base == "bytea" || strings.Contains(base, "binary") || base == "image":
		return tables.Bytes, 0, 0
	}
	return tables.Text, 0, 0
}
