// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Type names, and casts written the way the target spells them.

package translate

import (
	"regexp"
	"strings"
)

// family is what a type name means, whoever spelled it.
type family int

const (
	unknownType family = iota
	textType
	intType
	bigintType
	decimalType
	floatType
	dateType
	timestampType
	boolType
)

var typeFamilies = map[string]family{
	"text": textType, "varchar": textType, "char": textType, "character varying": textType,
	"character": textType, "string": textType, "nvarchar": textType, "nchar": textType,
	"int": intType, "integer": intType, "int4": intType, "smallint": intType, "int2": intType,
	"int32": intType, "signed": bigintType, "unsigned": bigintType,
	"bigint": bigintType, "int8": bigintType, "int64": bigintType, "signed integer": bigintType,
	"numeric": decimalType, "decimal": decimalType, "money": decimalType,
	"float": floatType, "double": floatType, "double precision": floatType, "float8": floatType,
	"real": floatType, "float64": floatType, "float32": floatType, "float4": floatType,
	"date": dateType, "date32": dateType,
	"timestamp": timestampType, "datetime": timestampType, "datetime2": timestampType,
	"timestamptz": timestampType, "timestamp with time zone": timestampType,
	"timestamp without time zone": timestampType, "datetime64": timestampType, "smalldatetime": timestampType,
	"boolean": boolType, "bool": boolType, "bit": boolType,
}

var typeShape = regexp.MustCompile(`^\s*([A-Za-z][A-Za-z0-9 ]*?)\s*(\(\s*(\d+)\s*(?:,\s*(\d+)\s*)?\))?\s*$`)

// typeName is how the target spells the type written as t, and whether it
// knew the type at all.
func (tr *translator) typeName(t string) (string, bool) {
	m := typeShape.FindStringSubmatch(t)
	if m == nil {
		return t, false
	}
	f, ok := typeFamilies[strings.ToLower(strings.Join(strings.Fields(m[1]), " "))]
	if !ok {
		return t, false
	}
	return tr.spell(f, m[3], m[4]), true
}

// spell writes a family in the target's terms, keeping a length or a
// precision where the target has a place for it.
func (tr *translator) spell(f family, p, s string) string {
	prec := "(38, 10)" // a bare DECIMAL is (10,0) in MySQL: every decimal place lost
	if p != "" && s != "" {
		prec = "(" + p + ", " + s + ")"
	} else if p != "" {
		prec = "(" + p + ", 0)"
	}
	names := map[family][6]string{
		// postgres, mysql, sqlserver, clickhouse, sqlite, duckdb
		textType:      {"text", "CHAR", "nvarchar(max)", "String", "TEXT", "VARCHAR"},
		intType:       {"integer", "SIGNED", "int", "Int32", "INTEGER", "INTEGER"},
		bigintType:    {"bigint", "SIGNED", "bigint", "Int64", "INTEGER", "BIGINT"},
		decimalType:   {"numeric" + prec, "DECIMAL" + prec, "decimal" + prec, "Decimal" + prec, "NUMERIC", "DECIMAL" + prec},
		floatType:     {"double precision", "DOUBLE", "float", "Float64", "REAL", "DOUBLE"},
		dateType:      {"date", "DATE", "date", "Date32", "TEXT", "DATE"},
		timestampType: {"timestamp", "DATETIME", "datetime2", "DateTime64(3)", "TEXT", "TIMESTAMP"},
		boolType:      {"boolean", "SIGNED", "bit", "Bool", "INTEGER", "BOOLEAN"},
	}[f]
	return names[tr.index()]
}

func (tr *translator) index() int {
	for i, d := range []Database{Postgres, MySQL, SQLServer, ClickHouse, SQLite, DuckDB} {
		if d == tr.to {
			return i
		}
	}
	return 0
}

// cast is expr converted to the type written as t, in the target's form.
//
// SQLite is the exception to CAST: it has no date type, and CAST(x AS DATE)
// is a numeric cast that turns '2024-03-01' into 2024. Its date functions are
// the conversion.
func (tr *translator) cast(expr []*node, t string, at *node) *node {
	name, ok := tr.typeName(t)
	if !ok {
		tr.note(at, "The type "+strings.TrimSpace(t)+" has no rule here. Check "+tr.to.Title()+" has it.")
	}
	if tr.to == SQLite {
		if f := typeFamilies[strings.ToLower(strings.TrimSpace(strings.SplitN(t, "(", 2)[0]))]; f == dateType {
			return fill("date($1)", expr)
		} else if f == timestampType {
			return fill("datetime($1)", expr)
		}
	}
	if tr.to == MySQL && typeFamilies[strings.ToLower(strings.TrimSpace(t))] == boolType {
		tr.note(at, "MySQL has no boolean cast. It is written as a number, 1 or 0.")
	}
	return fill("CAST($1 AS "+name+")", tr.rounding(expr, t))
}

// truncates are the databases whose CAST to a whole number drops the
// fraction; the others round it. 120.50 is 121 in Postgres and 120 in SQL
// Server, and an invoice total a cent out per line is a report nobody trusts.
var truncates = map[Database]bool{SQLServer: true, ClickHouse: true, SQLite: true}

// rounding makes a cast to a whole number, or to fewer decimal places, land
// where the source's would: rounded or cut off. Only ClickHouse cuts a
// decimal's places off, and SQLite keeps no scale at all, so those two are
// the decimal cases; SQL Server rounds a decimal like the rest.
func (tr *translator) rounding(expr []*node, t string) []*node {
	m := typeShape.FindStringSubmatch(t)
	if m == nil || len(expr) == 1 && (expr[0].tok.kind == str || expr[0].tok.kind == num) {
		return expr
	}
	f := typeFamilies[strings.ToLower(strings.Join(strings.Fields(m[1]), " "))]
	whole, scale := f == intType || f == bigintType, m[4]
	places := f == decimalType && scale != ""
	switch {
	case whole && truncates[tr.from] && !truncates[tr.to],
		places && tr.from == ClickHouse:
		tr.change("Casts that cut off the fraction, as " + tr.from.Title() + "'s do")
		return []*node{tr.cutOff(expr, scale)}
	case whole && !truncates[tr.from] && truncates[tr.to],
		places && (tr.to == ClickHouse || tr.to == SQLite):
		tr.change("Casts that round, as " + tr.from.Title() + "'s do")
		if scale == "" {
			scale = "0"
		}
		return []*node{fill("ROUND($1, "+scale+")", expr)}
	}
	return expr
}

func (tr *translator) cutOff(expr []*node, scale string) *node {
	if scale == "" {
		scale = "0"
	}
	switch tr.to {
	case MySQL:
		return fill("TRUNCATE($1, "+scale+")", expr)
	case SQLServer:
		return fill("ROUND($1, "+scale+", 1)", expr)
	}
	return fill("trunc($1, "+scale+")", expr)
}
