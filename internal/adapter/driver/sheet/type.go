// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The column types a spreadsheet column can be read as.

package sheet

// Type is a column's type, spelled as the engine that holds the table spells
// it.
type Type string

// The types a spreadsheet column can be read as. Nothing finer: a sheet does
// not know an INTEGER from a BIGINT, and guessing narrower is how row 40,001
// overflows.
const (
	Integer   Type = "BIGINT"
	Number    Type = "DOUBLE"
	Boolean   Type = "BOOLEAN"
	DateOnly  Type = "DATE"
	Timestamp Type = "TIMESTAMP"
	Text      Type = "VARCHAR"
)
