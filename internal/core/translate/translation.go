// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Translation is a statement rewritten for another database, with what
// changed and what a person should check.

package translate

// Translation is a statement rewritten for another database, with what
// changed and what a person should check.
type Translation struct {
	From Database `json:"from"`
	To   Database `json:"to"`
	SQL  string   `json:"sql"`
	// Changes say what was rewritten, one entry per kind of rewrite, in the
	// order first met.
	Changes []string `json:"changes,omitempty"`
	// Notes are what the rewrite could not vouch for. Empty means every
	// construct it met had an exact equivalent — which still is not proof:
	// a comparison run is.
	Notes []Note `json:"notes,omitempty"`
}

// Changed reports whether the statement is any different.
func (t Translation) Changed() bool { return len(t.Changes) > 0 }
