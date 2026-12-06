// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Google grid data to typed cells.

package google

import (
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
)

// spreadsheet is the part of Google's Spreadsheet resource a read asks for.
type spreadsheet struct {
	Sheets []struct {
		Properties struct {
			Title     string `json:"title"`
			SheetType string `json:"sheetType"`
		} `json:"properties"`
		Data []struct {
			RowData []struct {
				Values []cellData `json:"values"`
			} `json:"rowData"`
		} `json:"data"`
	} `json:"sheets"`
}

type cellData struct {
	Effective *struct {
		Number *float64 `json:"numberValue"`
		String *string  `json:"stringValue"`
		Bool   *bool    `json:"boolValue"`
	} `json:"effectiveValue"`
	Format struct {
		NumberFormat struct {
			Type string `json:"type"`
		} `json:"numberFormat"`
	} `json:"effectiveFormat"`
}

/*
tabs are the grid tabs, each cell as the type its format says it is.

A chart sheet has no grid and is skipped. Each tab is one data range, the
whole grid: no range was asked for, so Google answers with one.
*/
func (s spreadsheet) tabs() []sheet.Tab {
	out := make([]sheet.Tab, 0, len(s.Sheets))
	for _, sh := range s.Sheets {
		if t := sh.Properties.SheetType; t != "" && t != "GRID" {
			continue
		}
		tab := sheet.Tab{Title: sh.Properties.Title}
		for _, d := range sh.Data {
			for _, r := range d.RowData {
				row := make([]any, len(r.Values))
				for i, c := range r.Values {
					row[i] = c.value()
				}
				tab.Rows = append(tab.Rows, row)
			}
		}
		out = append(out, tab)
	}
	return out
}

/*
value is one cell as Go holds it.

A date in a sheet is a number with a date format on it, so the format decides:
DATE is a day, DATE_TIME an instant. TIME is a time of day with no day, which
no column type here holds honestly, so it is the text a person would read. An
error cell (#DIV/0!) is empty: its text is not data, and a number column with
one #REF! in it should still sum.
*/
func (c cellData) value() any {
	v := c.Effective
	switch {
	case v == nil:
		return nil
	case v.String != nil:
		return *v.String
	case v.Bool != nil:
		return *v.Bool
	case v.Number == nil:
		return nil
	}
	switch c.Format.NumberFormat.Type {
	case "DATE":
		return sheet.Date(sheet.FromSerial(*v.Number))
	case "DATE_TIME":
		return sheet.FromSerial(*v.Number)
	case "TIME":
		return sheet.FromSerial(*v.Number).Format(time.TimeOnly)
	}
	return *v.Number
}
