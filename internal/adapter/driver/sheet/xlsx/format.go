// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Number formats: which of them make a number a date or a time.

package xlsx

import "strings"

// kind is what a number format makes of the number under it.
type kind int

const (
	number kind = iota
	date
	clock
	stamp
)

/*
builtin is what one of the formats every spreadsheet program knows by number
makes of a number: 14–17 and the East Asian 27–36 and 50–58 are dates, 18–21
and 45–47 are times of day, 22 is both.
*/
func builtin(id int) kind {
	switch {
	case id >= 14 && id <= 17, id >= 27 && id <= 36, id >= 50 && id <= 58:
		return date
	case id >= 18 && id <= 21, id >= 45 && id <= 47:
		return clock
	case id == 22:
		return stamp
	}
	return number
}

/*
classify reads a format code the way a spreadsheet does, for what it shows.

What is quoted, escaped or bracketed is text or a colour and says nothing —
except an elapsed [h], which is a duration and read as a time. Of what is
left, y and d are a date, h and s a time; m is minutes beside h or s and the
month otherwise, which comes to the same verdict once the others are counted.
Only the first section counts: it is the one for positive numbers, which is
what a date is.
*/
func classify(code string) kind {
	if strings.EqualFold(strings.TrimSpace(code), "general") {
		return number
	}
	var hasDate, hasTime, hasMonth bool
	inQuote, inBracket := false, false
	for i := 0; i < len(code); i++ {
		c := code[i]
		switch {
		case inQuote:
			inQuote = c != '"'
			continue
		case inBracket:
			if c == ']' {
				inBracket = false
			} else if c == 'h' || c == 'H' || c == 's' || c == 'S' {
				hasTime = true
			}
			continue
		case c == '"':
			inQuote = true
			continue
		case c == '[':
			inBracket = true
			continue
		case c == '\\' || c == '_' || c == '*':
			i++
			continue
		case c == ';':
			i = len(code)
			continue
		}
		switch c | 0x20 {
		case 'y', 'd':
			hasDate = true
		case 'h', 's':
			hasTime = true
		case 'm':
			hasMonth = true
		}
	}
	if hasMonth && !hasTime {
		hasDate = true
	}
	switch {
	case hasDate && hasTime:
		return stamp
	case hasDate:
		return date
	case hasTime:
		return clock
	}
	return number
}
