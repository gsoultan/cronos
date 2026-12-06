// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Use is one column of this table, and what a report's statement does with
// it.

package tables

import "github.com/gsoultan/cronos/internal/core/translate"

// Use is one column of this table, and what a report's statement does with
// it — a translate.ColumnRef resolved to its table.
type Use struct {
	Column string         `json:"column"`
	Role   translate.Role `json:"role"`
}
