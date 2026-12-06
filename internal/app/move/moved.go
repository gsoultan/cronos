// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Moved is one dataset a move published.

package move

// Moved is one dataset a move published: the version it replaced and the one
// it stored, which is what an undo needs.
type Moved struct {
	Dataset string `json:"dataset"`
	Before  string `json:"before"`
	After   string `json:"after"`
}
