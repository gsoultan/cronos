// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Normalize and Fingerprint reduce a statement to its shape, keeping no value.

package workload

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

/*
Normalize reduces a statement to its shape.

String and number literals become ?, every placeholder style (, @p1, :name,
?) becomes ?, a list of them inside IN (…) becomes one, and whitespace and
case outside quoted identifiers are folded. Two queries that differ only in the
values they were asked about normalize to the same text, and that text holds
none of the values — which is the property the performance pages depend on.

A scanner rather than a regular expression, because quoting decides what is a
literal: '--' inside a string is not a comment, and a regex that does not know
that removes half a statement.
*/
func Normalize(statement string) string {
	var b strings.Builder
	b.Grow(len(statement))
	n := normalizer{in: statement, out: &b}
	n.run()
	return collapseLists(strings.TrimSpace(b.String()))
}

// Fingerprint names a normalized statement: sixteen hex digits of its SHA-256.
func Fingerprint(normalized string) string {
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:8])
}

// collapseLists folds "?, ?, ?" inside parentheses to "?", so an IN list of
// three and one of thirty are one statement.
func collapseLists(s string) string {
	for strings.Contains(s, "?, ?") {
		s = strings.ReplaceAll(s, "?, ?", "?")
	}
	return s
}
