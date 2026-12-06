// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A control chart's limits: how far either side of its average they sit.

package definition

import "fmt"

// DefaultSigma is where a control chart draws its limits when it names
// nowhere: three standard deviations, the Shewhart chart's, outside which a
// steady process strays about three times in a thousand.
const DefaultSigma = 3

// Spread is how many standard deviations either side of its average a
// control chart draws its limits.
func (b Block) Spread() float64 {
	if b.Sigma == 0 {
		return DefaultSigma
	}
	return b.Sigma
}

// validateSigma checks a control chart's limits: on a control chart alone,
// and between one and six deviations out. A control chart takes no series,
// which validateChartFields already refuses: its limits are one line's.
func (b Block) validateSigma(output string, i int) error {
	switch {
	case b.Sigma == 0:
		return nil
	case b.Chart != ControlChart:
		return fmt.Errorf("%w: %s chart %d sets sigma, which places a control chart's limits "+
			"and a %s chart has none", ErrInvalid, output, i, b.Chart)
	case b.Sigma < 1 || b.Sigma > 6:
		return fmt.Errorf("%w: %s chart %d draws its limits %g deviations out — want between "+
			"1 and 6, or leave it out for 3", ErrInvalid, output, i, b.Sigma)
	}
	return nil
}
