// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Spreadsheet API cell styles to typed cells.

package synology

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
)

// spreadsheet is the API's SpreadsheetData: the tabs and how big each is.
type spreadsheet struct {
	Sheets []struct {
		Properties struct {
			Title string `json:"title"`
		} `json:"properties"`
		RowCount int `json:"rowCount"`
		ColCount int `json:"colCount"`
	} `json:"sheets"`
}

// styles is GetStyleResponse: rows of cells, each with its value and format.
type styles struct {
	Rows []struct {
		Values []cellStyle `json:"values"`
	} `json:"rows"`
}

type cellStyle struct {
	Entered   json.RawMessage `json:"userEnteredValue"`
	Effective json.RawMessage `json:"effectiveValue"`
	Format    *cellFormat     `json:"effectiveFormat"`
	UserFmt   *cellFormat     `json:"userEnteredFormat"`
}

type cellFormat struct {
	NumberFormat *struct {
		Type string `json:"type"`
	} `json:"numberFormat"`
}

func (s styles) rows() [][]any {
	out := make([][]any, len(s.Rows))
	for i, r := range s.Rows {
		row := make([]any, len(r.Values))
		for j, c := range r.Values {
			row[j] = c.value()
		}
		out[i] = row
	}
	return out
}

/*
value is one cell as Go holds it.

The effective value where there is one — what a formula came to — and what
was typed where there is not: the API sets effectiveValue from a formula's
result, so a literal can arrive with only the value somebody entered. An error
({"error": "#DIV/0!"}) is empty, as it is from Google, and rich text is its
runs joined, which is what the cell shows.
*/
func (c cellStyle) value() any {
	raw := c.Effective
	if len(raw) == 0 || string(raw) == "null" {
		raw = c.Entered
	}
	var v any
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil {
		return nil
	}
	switch v := v.(type) {
	case float64:
		return dated(v, c.format())
	case map[string]any:
		return runs(v)
	}
	return v
}

func (c cellStyle) format() string {
	for _, f := range []*cellFormat{c.Format, c.UserFmt} {
		if f != nil && f.NumberFormat != nil {
			return f.NumberFormat.Type
		}
	}
	return ""
}

// dated reads a number by its format, as the Google reader does.
func dated(n float64, format string) any {
	switch format {
	case "DATE":
		return sheet.Date(sheet.FromSerial(n))
	case "DATE_TIME":
		return sheet.FromSerial(n)
	case "TIME":
		return sheet.FromSerial(n).Format(time.TimeOnly)
	}
	return n
}

// runs is a rich text cell's text, or nil for an error or anything else.
func runs(v map[string]any) any {
	parts, ok := v["v"].([]any)
	if v["t"] != "r" || !ok {
		return nil
	}
	var b strings.Builder
	for _, p := range parts {
		if m, ok := p.(map[string]any); ok {
			s, _ := m["tx"].(string)
			b.WriteString(s)
		}
	}
	return b.String()
}
