// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for textstyle.go.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestATextBlocksStyleIsHeadingOrNote(t *testing.T) {
	for _, style := range []string{"", "note", "heading", "h1", "h2"} {
		if err := mapReport(Block{Kind: TextBlock, Text: "x", Style: style}).Validate(); err != nil {
			t.Errorf("style %q: %v", style, err)
		}
	}
	err := mapReport(Block{Kind: TextBlock, Text: "x", Style: "banner"}).Validate()
	if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "want heading or note") {
		t.Errorf("an unknown style: %v", err)
	}
}
