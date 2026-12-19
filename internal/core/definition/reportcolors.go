// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A report's own series colours, checked.

package definition

import (
	"fmt"
	"regexp"
)

// MaxColors is how many series colours a report may set: as many as the
// palette has slots. A ninth series folds into the last, as it does unset.
const MaxColors = 8

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// validateColors accepts up to MaxColors colours written #rrggbb.
//
// Only the one spelling, because the same list reaches a browser's
// stylesheet and the typesetter, and the two agree on no other: a name like
// "teal" is a colour to one and an unknown word to the other.
func (r Report) validateColors() error {
	if len(r.Colors) > MaxColors {
		return fmt.Errorf("%w: report %q sets %d colors, at most %d", ErrInvalid, r.Name, len(r.Colors), MaxColors)
	}
	for i, c := range r.Colors {
		if !hexColor.MatchString(c) {
			return fmt.Errorf("%w: report %q color %d is %q, want #rrggbb", ErrInvalid, r.Name, i+1, c)
		}
	}
	return nil
}
