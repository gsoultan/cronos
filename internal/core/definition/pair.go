// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// validatePair checks the charts that read two metrics against each category: dumbbell, variance and butterfly.

package definition

import "fmt"

// validatePair checks a chart that reads two metrics against each category
// of x: a dumbbell, the one each row runs from and the one it runs to, and a
// variance, the plan each row is measured from and the actual measured to it.
func (b Block) validatePair(output string, i int) error {
	what := "the one each row runs from and the one it runs to"
	switch b.Chart {
	case VarianceChart:
		what = "the plan each row is measured from and the actual measured against it"
	case ButterflyChart:
		what = "the one drawn left of the names and the one drawn right"
	}
	switch {
	case b.Y.Field != "":
		return fmt.Errorf("%w: %s %s %d sets y — it reads two metrics, %s",
			ErrInvalid, output, b.Chart, i, what)
	case len(b.Metrics) != 2:
		return fmt.Errorf("%w: %s %s %d lists %d metrics — want two, %s",
			ErrInvalid, output, b.Chart, i, len(b.Metrics), what)
	case b.X.Field == "":
		return fmt.Errorf("%w: %s %s %d needs x to say what each row is", ErrInvalid, output, b.Chart, i)
	}
	for _, m := range b.Metrics {
		if err := m.validate(output, i, false); err != nil {
			return err
		}
	}
	return nil
}

// Lower reports whether a variance's fall below plan is the good news.
func (b Block) Lower() bool { return b.Better == "lower" }
