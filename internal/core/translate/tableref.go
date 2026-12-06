// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// TableRef is a table a statement reads, and what it calls it.

package translate

// TableRef is a table a statement reads, and what it calls it.
type TableRef struct {
	// Name is as written, schema included and quotes removed: sales.orders.
	Name  string `json:"name"`
	Alias string `json:"alias,omitempty"`
}
