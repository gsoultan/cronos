// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A line chart's forecast: how many periods past its last its trend runs.

package definition

import "fmt"

// MaxForecast is the furthest a line's trend is run past its data: two years
// of months. Further out, a straight line says more about the ruler than the
// business.
const MaxForecast = 24

// forecastGrains are the buckets a forecast can name the periods past the
// last one of: the ones whose labels carry their year.
var forecastGrains = map[string]bool{"month": true, "quarter": true, "year": true}

// validateForecast checks a line's forecast: on a line split by nothing,
// whose x is a date bucketed by month, quarter or year, and between one and
// MaxForecast periods ahead.
func (b Block) validateForecast(output string, i int) error {
	switch {
	case b.Forecast == 0:
		return nil
	case b.Chart != LineChart:
		return fmt.Errorf("%w: %s chart %d forecasts, which only a line chart draws",
			ErrInvalid, output, i)
	case b.Series.Field != "":
		return fmt.Errorf("%w: %s chart %d forecasts a line split by series — a forecast "+
			"runs one line's trend on, so draw one", ErrInvalid, output, i)
	case !forecastGrains[b.X.Grain]:
		return fmt.Errorf("%w: %s chart %d forecasts along %q, which is not a date bucketed "+
			"by month, quarter or year — the periods ahead need names", ErrInvalid, output, i, b.X.Field)
	case b.Forecast < 0 || b.Forecast > MaxForecast:
		return fmt.Errorf("%w: %s chart %d forecasts %d periods ahead — want 1 to %d",
			ErrInvalid, output, i, b.Forecast, MaxForecast)
	}
	return nil
}
