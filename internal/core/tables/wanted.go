// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Wanted names the columns whose numbers Tune needs measured.

package tables

// mostMeasured bounds how many columns one measuring scan counts: past it, a
// wide table's scan would cost more than the guess it improves.
const mostMeasured = 24

// Wanted names what to measure of t before tuning it: the columns whose
// distinct values decide an index's order or a dictionary, and the date
// column a partition would split by, if any.
func Wanted(t Table, uses []Use) (distinct []string, date string) {
	ev := gather(t, uses, Stats{})
	distinct = dedupe(append(append(append([]string{}, ev.eqs...), ev.joins...), ev.date))
	for _, c := range t.Columns {
		if c.Kind == Text && len(distinct) < mostMeasured {
			distinct = dedupe(append(distinct, c.Name))
		}
	}
	return first(distinct, mostMeasured), ev.date
}
