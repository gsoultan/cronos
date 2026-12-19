// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// How a text block is set: a heading over a section, or a note.

package definition

// Text styles a text block may take, and what each is drawn as. A note is
// what a block that says nothing is. h1 and h2 are what the JasperReports
// importer has always written, read as the heading they meant.
var textStyles = map[string]string{
	"": "note", "note": "note", "heading": "heading", "h1": "heading", "h2": "heading",
}

// TextStyle is how a text block is drawn: "heading" or "note".
func (b Block) TextStyle() string {
	if s, ok := textStyles[b.Style]; ok {
		return s
	}
	return "note"
}
