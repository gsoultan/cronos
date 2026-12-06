// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Number formatting for figures, tiles and table cells.

package run

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Formatting lives here so a number reads the same in a browser, a PDF and a
// spreadsheet. Doing it per renderer is how the tile and the document that
// followed it end up disagreeing about the same total.

// compact renders a headline number: 49_871_204.55 becomes "49.9M".
//
// A stat tile is read at a glance and the last six digits of a revenue figure
// are never the point. The table below it carries the exact value for anyone
// who needs it.
func compact(v float64) string {
	abs := v
	if abs < 0 {
		abs = -abs
	}
	switch {
	case abs >= 1e9:
		return trim(v/1e9) + "B"
	case abs >= 1e6:
		return trim(v/1e6) + "M"
	}
	// No thousands tier. Compacting is per value, so a threshold anywhere puts
	// two tiles side by side reading "13K" and "4,000" — and below a million
	// the grouped figure is short enough to read anyway. Millions is where the
	// exact digits stop being the point.
	return group(v, decimalsFor(v))
}

func trim(v float64) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	return strings.TrimSuffix(s, ".0")
}

// group renders a number with thousands separators.
//
// Grouped rather than bare: 49871204 and 4987120 are the same shape at a
// glance, and telling them apart is the whole job of a figure in a report.
func group(v float64, decimals int) string {
	s := strconv.FormatFloat(v, 'f', decimals, 64)

	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	whole, frac, _ := strings.Cut(s, ".")

	var out strings.Builder
	for i, d := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(d)
	}
	if frac != "" {
		out.WriteByte('.')
		out.WriteString(frac)
	}
	return sign + out.String()
}

// decimalsFor keeps whole numbers whole. A count of invoices is not 463.00.
func decimalsFor(v float64) int {
	if v == float64(int64(v)) {
		return 0
	}
	return 2
}

// cell renders one table value.
//
// The database's own type decides. A date arrives as a string and stays one; a
// number is grouped; a null is an em dash rather than the word "null" or an
// empty cell that reads as zero.
func cell(v any) string {
	switch t := v.(type) {
	case nil:
		return "—"
	case []byte:
		return string(t)
	case string:
		return t
	case bool:
		if t {
			return "Yes"
		}
		return "No"
	case float64:
		return group(t, decimalsFor(t))
	case float32:
		return group(float64(t), decimalsFor(float64(t)))
	case time.Time:
		return moment(t)
	case floater:
		f := t.Float64()
		return group(f, decimalsFor(f))
	}
	if n, ok := integer(v); ok {
		return group(n, 0)
	}
	return fmt.Sprint(v)
}

/*
moment renders a date or a timestamp the way the database would print it.

Postgres and DuckDB hand a DATE column back as a time.Time at midnight, and
fmt.Sprint of one is "2026-10-07 00:00:00 +0000 UTC" — which is what every
table showed for a date column on either of them, unnoticed because the demo
runs on SQLite and its dates are text. A date is its day; anything with a time
of day keeps it, without the zone name nobody asked for.
*/
func moment(t time.Time) string {
	if t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0 {
		return t.Format("2006-01-02")
	}
	return t.Format("2006-01-02 15:04:05")
}

/*
floater is a driver's own decimal type: DuckDB's Decimal, for one.

Declared by what it can do rather than imported, because naming the type would
pull a cgo driver into every build. Without it a DECIMAL column read through
DuckDB was neither a number nor text here, so a SUM rendered as an em dash and
a chart drew it as zero.
*/
type floater interface{ Float64() float64 }

// number coerces whatever a driver returned into a float.
//
// Drivers disagree about aggregates: an integer SUM comes back int64 from one
// and []byte from another, and a stat tile that renders "[52 57]" is the usual
// symptom. Returning ok rather than zero keeps "nothing matched" distinct from
// "the driver surprised us".
func number(v any) (float64, bool) {
	switch t := v.(type) {
	case nil:
		return 0, false
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case []byte:
		f, err := strconv.ParseFloat(string(t), 64)
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(t, 64)
		return f, err == nil
	case floater:
		return t.Float64(), true
	}
	return integer(v)
}

/*
integer is any of Go's integer types as a float.

Every width and both signs, because drivers decode a column into the type the
database declared it as. ClickHouse's COUNT(*) is a UInt64 and its narrower
columns are Int32, UInt8 and so on; caduceus hands each over as such. Reading
only int64 made a box plot say it held 0 rows and a histogram find nothing to
bin, over five rows that were plainly there.
*/
func integer(v any) (float64, bool) {
	switch t := v.(type) {
	case int:
		return float64(t), true
	case int8:
		return float64(t), true
	case int16:
		return float64(t), true
	case int32:
		return float64(t), true
	case int64:
		return float64(t), true
	case uint:
		return float64(t), true
	case uint8:
		return float64(t), true
	case uint16:
		return float64(t), true
	case uint32:
		return float64(t), true
	case uint64:
		return float64(t), true
	}
	return 0, false
}

// tableCell renders one table value in its column's format. A value that is
// not a number — a null, or text in a column somebody formatted — is the
// database's to say, as cell says it. Text that is a number is formatted:
// some drivers return a decimal as its digits.
func tableCell(nf numberFormat, v any) string {
	if nf.plain() {
		return cell(v)
	}
	n, ok := number(v)
	if !ok {
		return cell(v)
	}
	return nf.exact(n)
}
