// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Note is something in a translation a person should check, and where.

package translate

// Note is something in a translation a person should check, and where.
type Note struct {
	// Line is the line of the translated statement it is about, from 1.
	Line int    `json:"line"`
	Text string `json:"text"`
}
