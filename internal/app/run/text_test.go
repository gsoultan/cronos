// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package run covering text blocks.

package run_test

import (
	"encoding/json"
	"strings"
	"testing"
)

/*
A text block's style reached no viewer: the format took `style: h1` and the
view dropped it, so a section heading was drawn as a captioned note in a
half-width panel. It travels now, with the importer's h1 read as a heading.
*/
func TestATextBlockCarriesItsStyle(t *testing.T) {
	b := drawFormatted(t, `- kind: text
  style: heading
  text: Revenue
- kind: text
  text: Figures exclude returns.
- kind: text
  style: h1
  text: Imported`)
	for i, want := range []string{"heading", "note", "heading"} {
		if b[i].Style != want {
			t.Errorf("block %d is %q, want %q", i, b[i].Style, want)
		}
	}
	if b[1].Value != "Figures exclude returns." {
		t.Errorf("the note reads %q", b[1].Value)
	}
}

// The style reaches the wire. Blocks are written by a marshaller that emits
// only the keys a kind owns, and it did not know text owned this one: the
// view carried the style and every viewer still read a note.
func TestATextBlocksStyleIsOnTheWire(t *testing.T) {
	b := drawFormatted(t, `- kind: text
  style: heading
  text: Revenue`)
	raw, err := json.Marshal(b[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"style":"heading"`) {
		t.Errorf("the wire reads %s", raw)
	}
}
