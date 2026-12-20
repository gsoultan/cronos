// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Formula is a field worked out from two others, row by row.

package definition

import (
	"fmt"
	"regexp"
)

// Formula is a field worked out from two others, row by row: revenue less
// cost, revenue per order, a price with tax.
//
// Two operands and one operator, on purpose. Every shape this can take is one
// the compiler writes itself, from names the dataset declares and numbers it
// has checked, so there is no expression language here for an author to
// reach SQL through. Anything longer belongs in the dataset's SELECT.
type Formula struct {
	Left  string    `json:"left" yaml:"left"`
	Op    FormulaOp `json:"op" yaml:"op"`
	Right string    `json:"right" yaml:"right"`
}

// FormulaOp is what a formula does with its two operands.
type FormulaOp string

const (
	Add      FormulaOp = "add"
	Subtract FormulaOp = "subtract"
	Multiply FormulaOp = "multiply"
	Divide   FormulaOp = "divide"
)

// Valid reports whether o is a known operator.
func (o FormulaOp) Valid() bool {
	return o == Add || o == Subtract || o == Multiply || o == Divide
}

// Literal is the shape of a number a formula may carry: digits, an optional
// sign and an optional fraction. Nothing else, so the compiler can write it
// into SQL as it stands.
var Literal = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

// numeric are the field types arithmetic is defined on.
var numeric = map[string]bool{"number": true, "decimal": true, "integer": true}

// validateFormulas checks every formula against the fields it reads.
//
// An operand is a number or a field the query returns. Not another formula:
// the compiler works every formula out in one SELECT over the query, where a
// sibling's alias is not yet a column.
func (d Dataset) validateFormulas() error {
	for _, f := range d.Fields {
		if f.Formula == nil {
			continue
		}
		switch {
		case !f.Formula.Op.Valid():
			return fmt.Errorf("%w: field %q has operator %q, want add, subtract, multiply or divide",
				ErrInvalid, f.Name, f.Formula.Op)
		case !numeric[f.Type]:
			return fmt.Errorf("%w: field %q is worked out by arithmetic, so it is a number, not %s",
				ErrInvalid, f.Name, f.Type)
		}
		for _, operand := range []string{f.Formula.Left, f.Formula.Right} {
			if err := d.validateOperand(f.Name, operand); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d Dataset) validateOperand(name, operand string) error {
	if Literal.MatchString(operand) {
		return nil
	}
	of, ok := d.Field(operand)
	switch {
	case !ok:
		return fmt.Errorf("%w: field %q reads %q, which is neither a field nor a number",
			ErrInvalid, name, operand)
	case of.Formula != nil:
		return fmt.Errorf("%w: field %q reads %q, which is itself worked out — "+
			"use the fields %q reads", ErrInvalid, name, operand, operand)
	case !numeric[of.Type]:
		return fmt.Errorf("%w: field %q reads %q, which is %s, not a number",
			ErrInvalid, name, operand, of.Type)
	}
	return nil
}
