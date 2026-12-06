// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Scrub takes the values out of a database's error message.

package workload

import "strings"

/*
Scrub takes the values out of a database's error message: anything quoted,
with single or double quotes, and every number become "?".

Not Normalize, which keeps a double-quoted name because in SQL that is an
identifier. In an error message it is as often the value that would not parse
— `invalid input syntax for type integer: "ACME-42"` — and a message kept for
an administrator must not carry a tenant's data with it.
*/
func Scrub(msg string) string {
	var b strings.Builder
	for i := 0; i < len(msg); i++ {
		c := msg[i]
		switch {
		case c == '\'' || c == '"' || c == '`':
			j := strings.IndexByte(msg[i+1:], c)
			if j < 0 {
				j = len(msg) - i - 1
			}
			i += j + 1
			b.WriteByte('?')
		case isDigit(c):
			for i+1 < len(msg) && (isDigit(msg[i+1]) || msg[i+1] == '.') {
				i++
			}
			b.WriteByte('?')
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
