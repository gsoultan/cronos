// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Building small .xlsx workbooks for tests.

/*
Package xlsxtest writes small workbooks the way spreadsheet programs do: a
string table, a style per date, booleans as t="b", a formula's cached result,
and a row the file leaves out.
*/
package xlsxtest

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Formula is a cell holding a formula and what it last came to.
type Formula struct {
	Expr  string
	Value float64
}

// Error is a cell whose formula failed, as #DIV/0!.
type Error string

/*
Build is a workbook of these tabs, in this order. A cell is nil, string,
float64, int, bool, time.Time (written as a date when it has no time of day,
a date and time otherwise), Formula or Error. A row that is all nil is left
out of the file, as programs do.
*/
func Build(titles []string, tabs map[string][][]any) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	put := func(name, body string) {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	var shared []string
	index := map[string]int{}
	str := func(s string) int {
		if i, ok := index[s]; ok {
			return i
		}
		index[s] = len(shared)
		shared = append(shared, s)
		return index[s]
	}

	var sheets, rels, types strings.Builder
	for i, title := range titles {
		n := strconv.Itoa(i + 1)
		fmt.Fprintf(&sheets, `<sheet name="%s" sheetId="%s" r:id="rId%s"/>`, esc(title), n, n)
		fmt.Fprintf(&rels, `<Relationship Id="rId%s" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%s.xml"/>`, n, n)
		fmt.Fprintf(&types, `<Override PartName="/xl/worksheets/sheet%s.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, n)
		put("xl/worksheets/sheet"+n+".xml", worksheet(tabs[title], str))
	}
	put("[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>`+types.String()+`</Types>`)
	put("xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`+sheets.String()+`</sheets></workbook>`)
	put("xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+rels.String()+`<Relationship Id="rIdS" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`)
	// Style 1 is a built-in date (14); style 2 a custom date and time.
	put("xl/styles.xml", `<?xml version="1.0" encoding="UTF-8"?><styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><numFmts count="1"><numFmt numFmtId="164" formatCode="yyyy\-mm\-dd&quot; at &quot;hh:mm"/></numFmts><cellXfs count="3"><xf numFmtId="0"/><xf numFmtId="14"/><xf numFmtId="164"/></cellXfs></styleSheet>`)
	var sst strings.Builder
	for _, s := range shared {
		fmt.Fprintf(&sst, `<si><t xml:space="preserve">%s</t></si>`, esc(s))
	}
	put("xl/sharedStrings.xml", `<?xml version="1.0" encoding="UTF-8"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`+sst.String()+`</sst>`)
	_ = zw.Close()
	return buf.Bytes()
}

func worksheet(rows [][]any, str func(string) int) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for r, row := range rows {
		var cells strings.Builder
		for c, v := range row {
			ref := column(c) + strconv.Itoa(r+1)
			switch v := v.(type) {
			case string:
				fmt.Fprintf(&cells, `<c r="%s" t="s"><v>%d</v></c>`, ref, str(v))
			case float64:
				fmt.Fprintf(&cells, `<c r="%s"><v>%s</v></c>`, ref, strconv.FormatFloat(v, 'g', -1, 64))
			case int:
				fmt.Fprintf(&cells, `<c r="%s"><v>%d</v></c>`, ref, v)
			case bool:
				n := 0
				if v {
					n = 1
				}
				fmt.Fprintf(&cells, `<c r="%s" t="b"><v>%d</v></c>`, ref, n)
			case time.Time:
				style := 1
				if v.Hour() != 0 || v.Minute() != 0 || v.Second() != 0 {
					style = 2
				}
				days := v.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)).Hours() / 24
				fmt.Fprintf(&cells, `<c r="%s" s="%d"><v>%s</v></c>`, ref, style, strconv.FormatFloat(days, 'g', -1, 64))
			case Formula:
				fmt.Fprintf(&cells, `<c r="%s"><f>%s</f><v>%s</v></c>`, ref, esc(v.Expr), strconv.FormatFloat(v.Value, 'g', -1, 64))
			case Error:
				fmt.Fprintf(&cells, `<c r="%s" t="e"><f>1/0</f><v>%s</v></c>`, ref, esc(string(v)))
			}
		}
		if cells.Len() > 0 {
			fmt.Fprintf(&b, `<row r="%d">%s</row>`, r+1, cells.String())
		}
	}
	b.WriteString(`</sheetData></worksheet>`)
	return b.String()
}

func column(n int) string {
	s := ""
	for n++; n > 0; n = (n - 1) / 26 {
		s = string(rune('A'+(n-1)%26)) + s
	}
	return s
}

func esc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
