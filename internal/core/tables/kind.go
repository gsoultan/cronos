// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Kind is what a column holds, whichever database declared it.

package tables

// Kind is what a column holds, whichever database declared it.
type Kind string

// The kinds a column can be copied as.
const (
	Text      Kind = "text"
	Int       Kind = "int"
	BigInt    Kind = "bigint"
	Decimal   Kind = "decimal"
	Float     Kind = "float"
	Date      Kind = "date"
	Timestamp Kind = "timestamp"
	Bool      Kind = "bool"
	Bytes     Kind = "bytes"
)

// Temporal reports whether the kind is a date or a time.
func (k Kind) Temporal() bool { return k == Date || k == Timestamp }

// Numeric reports whether the kind is a number a report can sum.
func (k Kind) Numeric() bool { return k == Int || k == BigInt || k == Decimal || k == Float }
