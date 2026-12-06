// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Entry is a labelled fact in a group's corner block — account number, terms,
// an invoice count.

package document

// Entry is a labelled fact in a group's corner block — account number, terms,
// an invoice count.
type Entry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
