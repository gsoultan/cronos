// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Date cells, and reading a spreadsheet date serial.

package sheet

import "time"

// Date is a cell formatted as a date with no time of day.
//
// Its own type rather than a time.Time at midnight, because the column it
// sits in should be a DATE: grouped by day it is the same either way, and
// shown in a table a timestamp prints a 00:00:00 nobody typed.
type Date time.Time

// FromSerial reads a spreadsheet's date serial: days since 30 December 1899,
// the fraction being the time of day. Every spreadsheet since Lotus 1-2-3
// counts from there, including Google's and Synology's.
func FromSerial(serial float64) time.Time {
	const day = 24 * time.Hour
	whole := int64(serial)
	frac := serial - float64(whole)
	epoch := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	return epoch.AddDate(0, 0, int(whole)).Add(time.Duration(frac * float64(day)).Round(time.Second))
}
