// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// validateHeat reports why a table's coloured columns cannot be drawn.

package definition

import (
	"fmt"
	"slices"
)

// validateHeat reports why a table's coloured columns cannot be drawn: each
// names a column the table lists, once, and not one that already draws bars.
//
// Not with bars, because a cell coloured and barred says its size twice and
// leaves no colour for the bar's sign to show in.
func (b Block) validateHeat(output string, i int) error {
	seen := map[string]bool{}
	for _, name := range b.Heat {
		switch {
		case !slices.Contains(b.Columns, name):
			return fmt.Errorf("%w: %s table %d colours %q, which is not one of its columns",
				ErrInvalid, output, i, name)
		case seen[name]:
			return fmt.Errorf("%w: %s table %d colours %q twice", ErrInvalid, output, i, name)
		case slices.Contains(b.Bars, name):
			return fmt.Errorf("%w: %s table %d both colours %q and draws bars in it — choose one",
				ErrInvalid, output, i, name)
		}
		seen[name] = true
	}
	return nil
}
