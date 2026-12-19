// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for reportcolors.go.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestAReportsColorsAreHexAndAtMostEight(t *testing.T) {
	ok := Report{Name: "r", Colors: []string{"#0b6e4f", "#F2A541"}}
	if err := ok.validateColors(); err != nil {
		t.Errorf("two hex colours were refused: %v", err)
	}
	for _, c := range [][]string{
		{"teal"}, {"#fff"}, {"0b6e4f"}, {"#0b6e4f80"},
		{"#000001", "#000002", "#000003", "#000004", "#000005", "#000006", "#000007", "#000008", "#000009"},
	} {
		err := Report{Name: "r", Colors: c}.validateColors()
		if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "color") {
			t.Errorf("colors %v: %v", c, err)
		}
	}
}
