// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// SheetReader is a spreadsheet the federation can hold as tables.

package duckdb

import (
	"context"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
)

// SheetReader is a spreadsheet the federation can read whole and hold as
// tables: a Google Sheets client, or anything else that answers with tabs.
type SheetReader interface {
	Tabs(ctx context.Context) ([]sheet.Tab, error)
}
