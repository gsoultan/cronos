// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Grid writes the Spreadsheet resource a stand-in answers with.

package googletest

import (
	"encoding/json"
	"time"
)

// Cell is one cell of a Grid: a value and, for a number, its format type.
type Cell struct {
	V      any
	Format string
}

// Grid writes the Spreadsheet resource Google answers a grid read with, one
// tab per title. A string, bool or float64 cell is written as Google types it;
// a time.Time is written as a date serial formatted DATE.
func Grid(tabs map[string][][]any) string {
	var sheets []any
	for title, rows := range tabs {
		var rowData []any
		for _, row := range rows {
			var values []any
			for _, v := range row {
				values = append(values, cell(v))
			}
			rowData = append(rowData, map[string]any{"values": values})
		}
		sheets = append(sheets, map[string]any{
			"properties": map[string]any{"title": title, "sheetType": "GRID"},
			"data":       []any{map[string]any{"rowData": rowData}},
		})
	}
	b, _ := json.Marshal(map[string]any{"sheets": sheets})
	return string(b)
}

func cell(v any) map[string]any {
	switch v := v.(type) {
	case nil:
		return map[string]any{}
	case string:
		return map[string]any{"effectiveValue": map[string]any{"stringValue": v}}
	case bool:
		return map[string]any{"effectiveValue": map[string]any{"boolValue": v}}
	case time.Time:
		epoch := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		days := v.Sub(epoch).Hours() / 24
		return map[string]any{"effectiveValue": map[string]any{"numberValue": days},
			"effectiveFormat": map[string]any{"numberFormat": map[string]any{"type": "DATE"}}}
	case Cell:
		c := cell(v.V)
		c["effectiveFormat"] = map[string]any{"numberFormat": map[string]any{"type": v.Format}}
		return c
	}
	return map[string]any{"effectiveValue": map[string]any{"numberValue": v}}
}
