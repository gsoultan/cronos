// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// BlockCheck is one block of a report, compared on both sources.

package move

// BlockCheck is one block, compared. Source and Target are what each side
// drew, as JSON, given only when they differ.
type BlockCheck struct {
	Title  string `json:"title"`
	Same   bool   `json:"same"`
	Source string `json:"source,omitempty"`
	Target string `json:"target,omitempty"`
	// Note says what a person should know to read the verdict.
	Note string `json:"note,omitempty"`
}
