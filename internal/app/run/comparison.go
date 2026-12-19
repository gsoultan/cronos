// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Comparison: what a trended stat's change is measured against.

package run

import "context"

// Comparison is what a trended stat's change is measured against, chosen by
// the reader rather than the author: the same tile answers "how is this month
// going" and "is this October better than last October", and which question
// matters is the reader's.
type Comparison string

const (
	// ComparePrevious is the period before the last one: Oct against Sep.
	// The default, and what an empty value means.
	ComparePrevious Comparison = "previous"
	// CompareYear is the same period a year earlier: Oct 2026 against Oct
	// 2025, read whatever the reader's own period filter excludes.
	CompareYear Comparison = "year"
)

// Valid reports whether c is a comparison this build knows. A name it does
// not is refused rather than read as the default, so a client asking for a
// comparison that does not exist is told, not shown a different one.
func (c Comparison) Valid() bool {
	return c == "" || c == ComparePrevious || c == CompareYear
}

// comparisonKey carries a render's comparison to the stats drawn for it.
type comparisonKey struct{}

func withComparison(ctx context.Context, c Comparison) context.Context {
	if c == "" || c == ComparePrevious {
		return ctx
	}
	return context.WithValue(ctx, comparisonKey{}, c)
}

func comparisonFrom(ctx context.Context) Comparison {
	if c, ok := ctx.Value(comparisonKey{}).(Comparison); ok {
		return c
	}
	return ComparePrevious
}
