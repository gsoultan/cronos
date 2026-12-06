// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Role says whether a field is something to group by or something to aggregate.

package definition

// Role says whether a field is something to group by or something to
// aggregate. It is the distinction a report builder needs in order to stop
// offering "sum of customer name".
type Role string

const (
	Dimension Role = "dimension"
	Measure   Role = "measure"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool { return r == Dimension || r == Measure }
