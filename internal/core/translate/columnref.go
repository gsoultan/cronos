// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ColumnRef is one use of a column in a statement.

package translate

// ColumnRef is one use of a column in a statement.
//
// Qualifier is the table name or alias written before it, if any; which
// table an unqualified name belongs to takes the tables' columns to decide,
// so it is the reader's job, not this package's.
type ColumnRef struct {
	Qualifier string `json:"qualifier,omitempty"`
	Name      string `json:"name"`
	Role      Role   `json:"role"`
}
