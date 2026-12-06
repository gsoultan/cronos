// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// validateLevels checks a diverging chart's levels.

package definition

import "fmt"

// MaxLevels is the most levels a diverging chart lists: a seven-point scale,
// which is as fine as two hues either side of a middle stay told apart.
const MaxLevels = 7

// validateLevels checks a diverging chart's levels: at least two, at most
// MaxLevels, none blank and none twice.
func (b Block) validateLevels(output string, i int) error {
	if len(b.Levels) < 2 || len(b.Levels) > MaxLevels {
		return fmt.Errorf("%w: %s diverging %d lists %d levels — want 2 to %d, the most "+
			"negative first", ErrInvalid, output, i, len(b.Levels), MaxLevels)
	}
	seen := map[string]bool{}
	for _, l := range b.Levels {
		switch {
		case l == "":
			return fmt.Errorf("%w: %s diverging %d lists a blank level", ErrInvalid, output, i)
		case seen[l]:
			return fmt.Errorf("%w: %s diverging %d lists %q twice", ErrInvalid, output, i, l)
		}
		seen[l] = true
	}
	return nil
}
