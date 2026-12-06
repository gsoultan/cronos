// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for telling dates from numbers by format code.

package xlsx

import "testing"

func TestAFormatCodeSaysWhetherANumberIsADate(t *testing.T) {
	for code, want := range map[string]kind{
		"General":             number,
		"0.00":                number,
		`#,##0" days"`:        number,
		`"Day "0`:             number,
		`[Red]0.00`:           number,
		"yyyy-mm-dd":          date,
		"d/m/yy":              date,
		"mmm yyyy":            date,
		"hh:mm":               clock,
		"mm:ss":               clock,
		"[h]:mm":              clock,
		"yyyy-mm-dd hh:mm:ss": stamp,
		`dd/mm/yyyy;@`:        date,
		`[$-409]d-mmm-yy`:     date,
		`0.00;[Red]-0.00`:     number,
	} {
		if got := classify(code); got != want {
			t.Errorf("%s: %v, want %v", code, got, want)
		}
	}
}
