// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Table is the shape of a table being copied, as read from the source.

package tables

import "strings"

// Table is the shape of a table being copied, as read from the source.
type Table struct {
	// Name is the table's name without a schema: the target is a different
	// database, and its default schema is where the copy goes.
	Name    string   `json:"name"`
	Columns []Column `json:"columns"`
	// Key is the source's primary key, in order. Empty means it had none.
	Key []string `json:"key,omitempty"`
}

// Column returns the named column, matched without case.
func (t Table) Column(name string) (Column, bool) {
	for _, c := range t.Columns {
		if strings.EqualFold(c.Name, name) {
			return c, true
		}
	}
	return Column{}, false
}

// Keyed reports whether name is part of the key.
func (t Table) Keyed(name string) bool {
	for _, k := range t.Key {
		if strings.EqualFold(k, name) {
			return true
		}
	}
	return false
}
