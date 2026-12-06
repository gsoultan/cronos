// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package run covering integer.

package run

import "testing"

// A count read from ClickHouse is a UInt64, and its narrower columns are
// Int32, UInt8 and the rest. Each is a number, not a value the renderer skips.
func TestEveryIntegerWidthIsANumber(t *testing.T) {
	for _, v := range []any{int(5), int8(5), int16(5), int32(5), int64(5),
		uint(5), uint8(5), uint16(5), uint32(5), uint64(5)} {
		n, ok := number(v)
		if !ok || n != 5 {
			t.Errorf("%T(5) read as %v, %v", v, n, ok)
		}
		if got := cell(v); got != "5" {
			t.Errorf("%T(5) printed as %q", v, got)
		}
	}
}
