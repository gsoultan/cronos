// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// validateCandle checks a candlestick chart's four metrics.

package definition

import "fmt"

// validateCandle checks a candlestick chart: an x for its periods and four
// metrics in the order a price is quoted — open, high, low and close — with
// no y beside them.
func (b Block) validateCandle(output string, i int) error {
	switch {
	case b.Y.Field != "":
		return fmt.Errorf("%w: %s candlestick %d sets y — it reads four metrics, open, high, "+
			"low and close", ErrInvalid, output, i)
	case len(b.Metrics) != 4:
		return fmt.Errorf("%w: %s candlestick %d lists %d metrics — want four, open, high, low "+
			"and close, in that order", ErrInvalid, output, i, len(b.Metrics))
	case b.X.Field == "":
		return fmt.Errorf("%w: %s candlestick %d needs x to say what each candle's period is",
			ErrInvalid, output, i)
	}
	for _, m := range b.Metrics {
		if err := m.validate(output, i, false); err != nil {
			return err
		}
	}
	return nil
}
