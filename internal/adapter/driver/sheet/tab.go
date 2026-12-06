// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tab is one tab of a spreadsheet as a provider read it.

package sheet

/*
Tab is one tab of a spreadsheet as a provider read it.

Rows are the cells top to bottom, the first row being the header. A cell is
nil (empty), float64, bool, string, Date or time.Time — the types a spreadsheet
can hold, already told apart by the provider, which is the only party that
knows whether 46000 is a number or the sixth of December.
*/
type Tab struct {
	Title string
	Rows  [][]any
}
