// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for reading workbooks.

package xlsx_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/xlsx"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/xlsx/xlsxtest"
)

func day(y int, m time.Month, d int) sheet.Date {
	return sheet.Date(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}

func TestAWorkbookReadsAsTypedTabsInOrder(t *testing.T) {
	data := xlsxtest.Build([]string{"Orders", "Q1 Targets"}, map[string][][]any{
		"Orders": {
			{"Region", "Amount", "Shipped", "Placed", "At", "Ratio"},
			{"North", 120, true, time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC),
				time.Date(2026, 12, 6, 9, 30, 0, 0, time.UTC), xlsxtest.Formula{Expr: "B2/2", Value: 60}},
			nil,
			{"South & West", 80.5, false, nil, nil, xlsxtest.Error("#DIV/0!")},
		},
		"Q1 Targets": {{"Region", "Target"}, {"North", 1000}},
	})
	tabs, err := xlsx.Read(data)
	if err != nil {
		t.Fatal(err)
	}
	want := []sheet.Tab{
		{Title: "Orders", Rows: [][]any{
			{"Region", "Amount", "Shipped", "Placed", "At", "Ratio"},
			{"North", 120.0, true, day(2026, 12, 6), time.Date(2026, 12, 6, 9, 30, 0, 0, time.UTC), 60.0},
			nil,
			{"South & West", 80.5, false},
		}},
		{Title: "Q1 Targets", Rows: [][]any{{"Region", "Target"}, {"North", 1000.0}}},
	}
	if !reflect.DeepEqual(tabs, want) {
		t.Fatalf("tabs =\n%#v\nwant\n%#v", tabs, want)
	}
}

// A file another program wrote, so the reader is not only checked against the
// writer beside it.
func TestAWorkbookFromOpenpyxlReads(t *testing.T) {
	data, err := os.ReadFile("testdata/openpyxl.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	tabs, err := xlsx.Read(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(tabs) != 2 || tabs[0].Title != "Orders" || tabs[1].Title != "Q1 Targets" {
		t.Fatalf("tabs = %+v", tabs)
	}
	north := tabs[0].Rows[1]
	if north[0] != "North" || north[1] != 120.0 || north[2] != true || north[3] != day(2026, 12, 6) ||
		north[4] != time.Date(2026, 12, 6, 9, 30, 0, 0, time.UTC) {
		t.Fatalf("north = %#v", north)
	}
	if len(tabs[0].Rows) != 4 || tabs[0].Rows[3][0] != "South" {
		t.Fatalf("rows = %#v", tabs[0].Rows)
	}
	if tabs[1].Rows[0][2] != "Note" || tabs[1].Rows[1][1] != 1000.0 {
		t.Fatalf("targets = %#v", tabs[1].Rows)
	}
}

func TestAFileThatIsNotAWorkbookIsRefused(t *testing.T) {
	for _, data := range [][]byte{[]byte(`{"success":false,"error":{"code":1001}}`), zipOf(map[string]string{"a.txt": "x"})} {
		if _, err := xlsx.Read(data); !errors.Is(err, xlsx.ErrNotWorkbook) {
			t.Errorf("err = %v", err)
		}
	}
}

// A part that unpacks past the budget is refused once it gets there, rather
// than unpacked into memory first.
func TestAWorkbookThatUnpacksTooLargeIsRefused(t *testing.T) {
	data := zipOf(map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="a" r:id="r1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="r1" Target="worksheets/a.xml"/></Relationships>`,
		"xl/worksheets/a.xml":        `<worksheet><sheetData>` + strings.Repeat(`<row><c><v>1</v></c></row>`, 1<<20/25+1) + `</sheetData></worksheet>`,
	})
	if _, err := xlsx.ReadWithin(data, 1<<20); !errors.Is(err, xlsx.ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
}

func zipOf(parts map[string]string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range parts {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	return buf.Bytes()
}
