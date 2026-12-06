// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reading one worksheet's cells into rows.

package xlsx

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
)

// The largest grid a spreadsheet program makes, and so the furthest a cell
// reference is believed.
const (
	maxRows = 1 << 20
	maxCols = 1 << 14
)

// cell is one <c> as the file holds it.
type cell struct {
	Ref    string `xml:"r,attr"`
	Type   string `xml:"t,attr"`
	Style  int    `xml:"s,attr"`
	Value  string `xml:"v"`
	Inline struct {
		T string `xml:"t"`
		R []struct {
			T string `xml:"t"`
		} `xml:"r"`
	} `xml:"is"`
}

/*
worksheet is a sheet's rows, top to bottom, with the gaps a file leaves out
put back: a row or a cell the file skips is empty, and where it sits is
part of what it means — the header is the first row that is not.

Read a cell at a time rather than as one document, because a sheet of a
hundred thousand rows decoded whole is the file several times over in memory.
*/
func (b *book) worksheet(part string) ([][]any, error) {
	rc, ok, err := b.open(part)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: the workbook names %s, which it does not hold", ErrNotWorkbook, part)
	}
	defer rc.Close()
	dec := xml.NewDecoder(rc)
	var rows [][]any
	row, col := -1, 0
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, b.broken(part, err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "row":
			row, col = row+1, 0
			for _, a := range start.Attr {
				if a.Name.Local == "r" {
					if n, err := strconv.Atoi(a.Value); err == nil && n > row && n <= maxRows {
						row = n - 1
					}
				}
			}
		case "c":
			var c cell
			if err := dec.DecodeElement(&c, &start); err != nil {
				return nil, b.broken(part, err)
			}
			r, k := row, col
			if c.Ref != "" {
				var ok bool
				if r, k, ok = position(c.Ref); !ok {
					return nil, fmt.Errorf("%w: %s: a cell at %q", ErrNotWorkbook, part, c.Ref)
				}
			}
			if r < 0 {
				r = 0
			}
			col = k + 1
			v := b.value(c)
			if v == nil {
				continue
			}
			for len(rows) <= r {
				rows = append(rows, nil)
			}
			for len(rows[r]) <= k {
				rows[r] = append(rows[r], nil)
			}
			rows[r][k] = v
		}
	}
}

// value is one cell as Go holds it: nil, float64, bool, string, sheet.Date or
// time.Time. An error (#DIV/0!) is empty, as it is from Google.
func (b *book) value(c cell) any {
	switch c.Type {
	case "s":
		i, err := strconv.Atoi(strings.TrimSpace(c.Value))
		if err != nil || i < 0 || i >= len(b.strings) {
			return nil
		}
		return b.strings[i]
	case "str":
		return c.Value
	case "inlineStr":
		if len(c.Inline.R) == 0 {
			return c.Inline.T
		}
		var sb strings.Builder
		for _, r := range c.Inline.R {
			sb.WriteString(r.T)
		}
		return sb.String()
	case "b":
		return strings.TrimSpace(c.Value) == "1"
	case "e":
		return nil
	case "d":
		// ISO 8601, which strict files and some exporters write instead of
		// a serial: a date alone, or a date and a time.
		v := strings.TrimSuffix(strings.TrimSpace(c.Value), "Z")
		if t, err := time.Parse(time.DateOnly, v); err == nil {
			return sheet.Date(t)
		}
		if t, err := time.Parse("2006-01-02T15:04:05", v); err == nil {
			return t
		}
		return nil
	}
	if strings.TrimSpace(c.Value) == "" {
		return nil
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(c.Value), 64)
	if err != nil {
		return nil
	}
	switch b.formats[c.Style] {
	case date:
		return sheet.Date(sheet.FromSerial(n))
	case stamp:
		return sheet.FromSerial(n)
	case clock:
		return sheet.FromSerial(n).Format(time.TimeOnly)
	}
	return n
}

// position is a reference like "AB12" as a zero-based row and column.
func position(ref string) (row, col int, ok bool) {
	i := 0
	for i < len(ref) && ref[i] >= 'A' && ref[i] <= 'Z' {
		col = col*26 + int(ref[i]-'A'+1)
		if col > maxCols {
			return 0, 0, false
		}
		i++
	}
	if i == 0 || i == len(ref) {
		return 0, 0, false
	}
	n, err := strconv.Atoi(ref[i:])
	if err != nil || n < 1 || n > maxRows {
		return 0, 0, false
	}
	return n - 1, col - 1, true
}
