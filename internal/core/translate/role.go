// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Role is what a statement does with a column, as far as indexing cares.

package translate

// Role is what a statement does with a column, as far as indexing cares.
type Role string

// The roles a column plays.
const (
	Filtered Role = "filter"  // compared for equality: =, IN, LIKE
	Ranged   Role = "range"   // compared by order: <, >=, BETWEEN
	Joined   Role = "join"    // in a JOIN's ON
	Grouped  Role = "group"   // in GROUP BY
	Ordered  Role = "order"   // in ORDER BY
	Bucketed Role = "bucket"  // truncated or taken apart as a date
	Measured Role = "measure" // aggregated: SUM, AVG, MIN, MAX, COUNT
	Selected Role = "select"  // only read
)
