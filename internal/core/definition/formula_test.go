// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for formula.go.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func withFormula(f Formula, typ string) Dataset {
	d := good()
	d.Fields = append(d.Fields,
		Field{Name: "cost", Type: "decimal", Role: Measure, Aggregate: "sum"},
		Field{Name: "worked", Type: typ, Role: Measure, Aggregate: "sum", Formula: &f})
	return d
}

func TestAFormulaOverNumbersValidates(t *testing.T) {
	for _, f := range []Formula{
		{Left: "total", Op: Subtract, Right: "cost"},
		{Left: "total", Op: Divide, Right: "cost"},
		{Left: "total", Op: Multiply, Right: "1.1"},
		{Left: "-2", Op: Add, Right: "total"},
	} {
		if err := withFormula(f, "decimal").Validate(); err != nil {
			t.Errorf("%+v: %v", f, err)
		}
	}
}

func TestAFormulaIsRefused(t *testing.T) {
	cases := []struct {
		name string
		f    Formula
		typ  string
		says string
	}{
		{"an unknown operator", Formula{Left: "total", Op: "power", Right: "cost"}, "decimal", "want add"},
		{"a field nobody declared", Formula{Left: "total", Op: Add, Right: "tax"}, "decimal", "neither a field"},
		{"text as an operand", Formula{Left: "id", Op: Add, Right: "total"}, "decimal", "not a number"},
		{"a formula as an operand", Formula{Left: "worked", Op: Add, Right: "total"}, "decimal", "itself worked out"},
		{"SQL as an operand", Formula{Left: "total", Op: Add, Right: "1) OR (1=1"}, "decimal", "neither a field"},
		{"a result that is text", Formula{Left: "total", Op: Add, Right: "cost"}, "string", "a number, not string"},
	}
	for _, c := range cases {
		err := withFormula(c.f, c.typ).Validate()
		if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want one saying %q", c.name, err, c.says)
		}
	}
}
