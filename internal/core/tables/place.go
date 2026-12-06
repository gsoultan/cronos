// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Place names a table in one of a project's datasources.

package tables

import "github.com/gsoultan/cronos/internal/core/translate"

// Place names a table in one of a project's datasources: which source, the
// database it speaks, and the table — schema.name or a bare name.
type Place struct {
	Source   string             `json:"source"`
	Database translate.Database `json:"database"`
	Table    string             `json:"table"`
}
