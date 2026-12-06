// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reading a workbook: its parts, in the order they depend on each other.

package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
)

/*
MaxUnpacked is the most a workbook may weigh unpacked, every part together.

A worksheet's XML is ten to twenty times its packed size, so this is a
workbook of a few tens of megabytes as somebody downloads it: past that it is
a table that belongs in a database, and before it, a zip that unpacks to
gigabytes from a few kilobytes is refused rather than read.
*/
const MaxUnpacked = 512 << 20

// ErrNotWorkbook is a file that is not an .xlsx workbook.
var ErrNotWorkbook = errors.New("xlsx: not an .xlsx workbook")

// ErrTooLarge is a workbook that unpacks past MaxUnpacked.
var ErrTooLarge = errors.New("xlsx: the workbook unpacks larger than cronos reads")

// Read is every worksheet in the workbook, in the order its tabs are shown.
func Read(data []byte) ([]sheet.Tab, error) {
	return read(data, MaxUnpacked)
}

func read(data []byte, budget int64) ([]sheet.Tab, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNotWorkbook, err)
	}
	b := &book{parts: map[string]*zip.File{}, budget: budget}
	for _, f := range zr.File {
		b.parts[strings.TrimPrefix(f.Name, "/")] = f
	}
	sheets, err := b.workbook()
	if err != nil {
		return nil, err
	}
	if b.strings, err = b.sharedStrings(); err != nil {
		return nil, err
	}
	if b.formats, err = b.styles(); err != nil {
		return nil, err
	}
	tabs := make([]sheet.Tab, 0, len(sheets))
	for _, s := range sheets {
		rows, err := b.worksheet(s.part)
		if err != nil {
			return nil, fmt.Errorf("tab %q: %w", s.name, err)
		}
		tabs = append(tabs, sheet.Tab{Title: s.name, Rows: rows})
	}
	return tabs, nil
}

// book is a workbook being read: its parts and what has been read from them.
type book struct {
	parts   map[string]*zip.File
	budget  int64
	over    bool
	strings []string
	formats map[int]kind
}

// open is a part, read through what is left of the workbook's budget.
func (b *book) open(name string) (io.ReadCloser, bool, error) {
	f, ok := b.parts[name]
	if !ok {
		return nil, false, nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil, true, fmt.Errorf("%w: %s: %v", ErrNotWorkbook, name, err)
	}
	return &budgeted{rc: rc, b: b}, true, nil
}

// budgeted counts what a part unpacks to against the workbook's budget.
type budgeted struct {
	rc io.ReadCloser
	b  *book
}

func (r *budgeted) Read(p []byte) (int, error) {
	if r.b.budget <= 0 {
		r.b.over = true
		return 0, ErrTooLarge
	}
	if int64(len(p)) > r.b.budget {
		p = p[:r.b.budget]
	}
	n, err := r.rc.Read(p)
	r.b.budget -= int64(n)
	return n, err
}

func (r *budgeted) Close() error { return r.rc.Close() }

// decode reads a whole part as XML into v; a part that is not there is left
// as v was.
func (b *book) decode(name string, v any) (bool, error) {
	rc, ok, err := b.open(name)
	if !ok || err != nil {
		return ok, err
	}
	defer rc.Close()
	if err := xml.NewDecoder(rc).Decode(v); err != nil {
		return true, b.broken(name, err)
	}
	return true, nil
}

type sheetRef struct{ name, part string }

/*
workbook is the worksheets, by name, and the part each is in.

The workbook names its sheets and gives each a relationship id; the
relationships part says which file that id is. Both namespaces a relationship
id can be written in — transitional and strict — are taken, by matching the
attribute's local name.
*/
func (b *book) workbook() ([]sheetRef, error) {
	var wb struct {
		Sheets []struct {
			Name  string     `xml:"name,attr"`
			Attrs []xml.Attr `xml:",any,attr"`
		} `xml:"sheets>sheet"`
	}
	if ok, err := b.decode("xl/workbook.xml", &wb); err != nil {
		return nil, err
	} else if !ok {
		return nil, fmt.Errorf("%w: it has no xl/workbook.xml", ErrNotWorkbook)
	}
	var rels struct {
		Rel []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if _, err := b.decode("xl/_rels/workbook.xml.rels", &rels); err != nil {
		return nil, err
	}
	targets := map[string]string{}
	for _, r := range rels.Rel {
		t := r.Target
		if strings.HasPrefix(t, "/") {
			t = strings.TrimPrefix(t, "/")
		} else {
			t = path.Clean(path.Join("xl", t))
		}
		targets[r.ID] = t
	}
	out := make([]sheetRef, 0, len(wb.Sheets))
	for _, s := range wb.Sheets {
		for _, a := range s.Attrs {
			if a.Name.Local == "id" && strings.Contains(a.Name.Space, "relationships") {
				if t, ok := targets[a.Value]; ok {
					out = append(out, sheetRef{name: s.Name, part: t})
				}
			}
		}
	}
	return out, nil
}

// sharedStrings is the workbook's string table: a cell of type s holds an
// index into it. Rich text is its runs joined, which is what the cell shows;
// phonetic guides are not part of the text.
func (b *book) sharedStrings() ([]string, error) {
	var sst struct {
		SI []struct {
			T string `xml:"t"`
			R []struct {
				T string `xml:"t"`
			} `xml:"r"`
		} `xml:"si"`
	}
	if _, err := b.decode("xl/sharedStrings.xml", &sst); err != nil {
		return nil, err
	}
	out := make([]string, len(sst.SI))
	for i, si := range sst.SI {
		if len(si.R) == 0 {
			out[i] = si.T
			continue
		}
		var sb strings.Builder
		for _, r := range si.R {
			sb.WriteString(r.T)
		}
		out[i] = sb.String()
	}
	return out, nil
}

// styles is, for each cell style index, what its number format makes of a
// number.
func (b *book) styles() (map[int]kind, error) {
	var st struct {
		NumFmts []struct {
			ID   int    `xml:"numFmtId,attr"`
			Code string `xml:"formatCode,attr"`
		} `xml:"numFmts>numFmt"`
		Xfs []struct {
			NumFmt int `xml:"numFmtId,attr"`
		} `xml:"cellXfs>xf"`
	}
	if _, err := b.decode("xl/styles.xml", &st); err != nil {
		return nil, err
	}
	custom := map[int]string{}
	for _, f := range st.NumFmts {
		custom[f.ID] = f.Code
	}
	out := map[int]kind{}
	for i, xf := range st.Xfs {
		k := builtin(xf.NumFmt)
		if code, ok := custom[xf.NumFmt]; ok {
			k = classify(code)
		}
		if k != number {
			out[i] = k
		}
	}
	return out, nil
}

// broken is why a part could not be read: the budget, when it ran out on the
// way — the XML decoder does not wrap the reader's error — or a damaged file.
func (b *book) broken(name string, err error) error {
	if b.over {
		return ErrTooLarge
	}
	return fmt.Errorf("%w: %s: %v", ErrNotWorkbook, name, err)
}
