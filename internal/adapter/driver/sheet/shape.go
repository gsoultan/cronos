// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Shape turns a tab of cells into a table with one type per column.

package sheet

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// ErrTooLarge is a tab with more rows than its source allows.
var ErrTooLarge = errors.New("sheet: more rows than the source allows")

/*
Shape reads a tab as a table.

The first row with anything in it is the header; rows above it are the
whitespace people leave at the top of a sheet. A column is whatever the header
or any row reaches, so data under a blank header is kept as column_<n> rather
than dropped — a header somebody forgot to type is not a column nobody wants.

Each column gets one type, the narrowest every cell in it fits. A column of
numbers with one "n/a" is text: refusing the tab would stop every report over
it for one cell, and nulling the cell would make a sum quietly wrong. Text is
what the sheet says, and a dataset can CAST what it knows better about.
*/
func Shape(tab Tab, maxRows int) (Table, error) {
	rows := trim(tab.Rows)
	if len(rows) == 0 {
		return Table{Name: tab.Title}, nil
	}
	header, body := rows[0], rows[1:]
	if maxRows > 0 && len(body) > maxRows {
		return Table{}, fmt.Errorf("%w: tab %q has %d rows and the limit is %d",
			ErrTooLarge, tab.Title, len(body), maxRows)
	}
	width := 0
	for _, r := range rows {
		width = max(width, len(r))
	}
	cols := names(header, width)
	for i := range cols {
		cols[i].Type = typeOf(body, i)
	}
	out := make([][]any, len(body))
	for r, row := range body {
		vals := make([]any, width)
		for c := range width {
			vals[c] = convert(cell(row, c), cols[c].Type)
		}
		out[r] = vals
	}
	return Table{Name: tab.Title, Columns: cols, Rows: out}, nil
}

// trim drops rows with nothing in them and the empty cells at each row's end,
// so a sheet's width is what holds data rather than what was once formatted.
func trim(rows [][]any) [][]any {
	out := make([][]any, 0, len(rows))
	for _, r := range rows {
		end := len(r)
		for end > 0 && empty(r[end-1]) {
			end--
		}
		if end > 0 {
			out = append(out, r[:end])
		}
	}
	return out
}

func empty(v any) bool {
	if v == nil {
		return true
	}
	s, ok := v.(string)
	return ok && strings.TrimSpace(s) == ""
}

func cell(row []any, i int) any {
	if i >= len(row) || empty(row[i]) {
		return nil
	}
	return row[i]
}

/*
names are the header's cells as column names, made unique.

Unique without regard to case, because the engine's identifiers are: a sheet
headed "Total" and "total" would otherwise make a table that cannot be created,
and the error would name neither column.
*/
func names(header []any, width int) []Column {
	cols := make([]Column, width)
	seen := map[string]bool{}
	for i := range width {
		name := strings.TrimSpace(text(cell(header, i)))
		if name == "" {
			name = "column_" + strconv.Itoa(i+1)
		}
		base := name
		for n := 2; seen[strings.ToLower(name)]; n++ {
			name = base + "_" + strconv.Itoa(n)
		}
		seen[strings.ToLower(name)] = true
		cols[i].Name = name
	}
	return cols
}

// typeOf is the narrowest type every non-empty cell of column i fits.
func typeOf(rows [][]any, i int) Type {
	var nums, ints, bools, dates, times, n int
	for _, row := range rows {
		switch v := cell(row, i).(type) {
		case nil:
			continue
		case float64:
			nums++
			if v == math.Trunc(v) && math.Abs(v) < 1<<53 {
				ints++
			}
		case bool:
			bools++
		case Date:
			dates++
		case time.Time:
			times++
		}
		n++
	}
	switch {
	case n == 0:
		return Text
	case ints == n:
		return Integer
	case nums == n:
		return Number
	case bools == n:
		return Boolean
	case dates == n:
		return DateOnly
	case dates+times == n:
		return Timestamp
	}
	return Text
}

// convert is one cell as the Go value its column's type takes.
func convert(v any, t Type) any {
	if v == nil {
		return nil
	}
	switch t {
	case Integer:
		return int64(v.(float64))
	case Number, Boolean:
		return v
	case DateOnly:
		return time.Time(v.(Date))
	case Timestamp:
		if d, ok := v.(Date); ok {
			return time.Time(d)
		}
		return v
	}
	return text(v)
}

// text is a cell as the sheet would print it, near enough to search on.
func text(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		if v {
			return "TRUE"
		}
		return "FALSE"
	case Date:
		return time.Time(v).Format(time.DateOnly)
	case time.Time:
		return v.Format(time.DateTime)
	}
	return fmt.Sprint(v)
}
