// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// MySQL marks arguments positionally and truncates with DATE_FORMAT.

package query

import "fmt"

// MySQL marks arguments positionally and truncates with DATE_FORMAT.
type MySQL struct{}

func (MySQL) At(int) string { return "?" }

func (MySQL) Bucket(grain, expr string) (string, error) {
	f, ok := formats[grain]
	if !ok {
		return "", unsupportedGrain("mysql", grain)
	}
	return fmt.Sprintf("DATE_FORMAT(%s, '%s')", expr, f), nil
}

// Limit is a trailing clause here.
func (MySQL) Limit(n int) (string, string) {
	return "", fmt.Sprintf("\nLIMIT %d", n)
}

// Ln is the natural logarithm.
func (MySQL) Ln(expr string) string { return "LN(" + expr + ")" }
