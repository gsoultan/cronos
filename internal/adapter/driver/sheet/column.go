// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Column is one named, typed column of a shaped table.

package sheet

// Column is one column of a shaped table: what the header called it and the
// one type every cell under it was read as.
type Column struct {
	Name string
	Type Type
}
