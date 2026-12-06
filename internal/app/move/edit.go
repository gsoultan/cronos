// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Edit is one dataset a move is asked to change.

package move

// Edit is one dataset a move is asked to change, as the person reviewed it.
type Edit struct {
	Dataset string `json:"dataset"`
	// Version is the stored version the person reviewed; empty skips the
	// check.
	Version string `json:"version,omitempty"`
	// Query and RowScopes replace the translation, for SQL the person
	// rewrote where a note asked them to. Empty means the translation.
	Query     string   `json:"query,omitempty"`
	RowScopes []string `json:"rowScopes,omitempty"`
}
