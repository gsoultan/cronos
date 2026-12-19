// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Adds a dataset's formula fields to its query as columns.

package query

import (
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/core/definition"
)

// formulaAlias names the query when its formula fields are added over it.
const formulaAlias = "cronos_query"

// withFormulas selects every column of the query and each formula besides.
//
// Done once, under row scope and filters, so a formula is a column to every
// one of them: a block can chart it, a filter can bind to it, a predicate can
// read it, exactly as if the query had returned it.
func withFormulas(ds definition.Dataset, inner string) (string, error) {
	var cols []string
	for _, f := range ds.Fields {
		if f.Formula == nil {
			continue
		}
		expr, err := formulaSQL(ds, *f.Formula)
		if err != nil {
			return "", fmt.Errorf("field %q: %w", f.Name, err)
		}
		cols = append(cols, expr+" AS "+f.Name)
	}
	if len(cols) == 0 {
		return inner, nil
	}
	return fmt.Sprintf("SELECT %s.*, %s\nFROM (\n%s\n) AS %s",
		formulaAlias, strings.Join(cols, ", "), trimStatement(inner), formulaAlias), nil
}

// formulaSQL writes one formula.
//
// Division is by NULLIF so a zero divisor gives no value rather than an
// error that fails the whole statement, and the dividend is scaled by 1.0 so
// two whole numbers do not divide as integers: 7 / 2 is 3 in Postgres and
// SQL Server, and a revenue-per-order that silently drops the cents is worse
// than one that is missing.
func formulaSQL(ds definition.Dataset, f definition.Formula) (string, error) {
	l, err := operand(ds, f.Left)
	if err != nil {
		return "", err
	}
	r, err := operand(ds, f.Right)
	if err != nil {
		return "", err
	}
	switch f.Op {
	case definition.Add:
		return "(" + l + " + " + r + ")", nil
	case definition.Subtract:
		return "(" + l + " - " + r + ")", nil
	case definition.Multiply:
		return "(" + l + " * " + r + ")", nil
	case definition.Divide:
		return "(" + l + " * 1.0 / NULLIF(" + r + ", 0))", nil
	}
	return "", fmt.Errorf("%w: %q is not an operator", ErrBadTemplate, f.Op)
}

// operand is a checked number or a field the query returns, qualified so it
// can never be read as anything else.
func operand(ds definition.Dataset, s string) (string, error) {
	if definition.Literal.MatchString(s) {
		return s, nil
	}
	f, ok := ds.Field(s)
	if !ok || f.Formula != nil {
		return "", fmt.Errorf("%w: %q is not a field the query returns", ErrBadTemplate, s)
	}
	return formulaAlias + "." + f.Name, nil
}
