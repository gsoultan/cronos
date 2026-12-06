// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Converts a value read from one database into one another binds.

package tablecopy

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// layouts are the ways a date or time arrives as text: from SQLite, which
// stores them so, or from a driver that hands them over unparsed.
var layouts = []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05", "2006-01-02"}

func toTime(v any) (time.Time, bool) {
	switch x := v.(type) {
	case time.Time:
		return x, true
	case []byte:
		return toTime(string(x))
	case string:
		for _, l := range layouts {
			if t, err := time.Parse(l, strings.TrimSpace(x)); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}

// convert makes v, read from a column of kind c, something to's driver binds
// into the column Create made for it. A nil stays nil.
func convert(v any, c tables.Column, to translate.Database) (any, error) {
	if v == nil {
		return nil, nil
	}
	if b, ok := v.([]byte); ok && c.Kind != tables.Bytes {
		v = string(b)
	}
	switch c.Kind {
	case tables.Date, tables.Timestamp:
		return when(v, c, to)
	case tables.Bool:
		return truth(v, to)
	case tables.Int, tables.BigInt:
		return whole(v)
	case tables.Decimal:
		return decimal(v, c, to)
	case tables.Float:
		return real(v)
	case tables.Text:
		if s, ok := v.(string); ok {
			return s, nil
		}
		return fmt.Sprint(v), nil
	}
	return v, nil
}

// when is a date or time as to holds one: text in SQLite, a time elsewhere.
// A date is midnight UTC, so no zone moves it to the day before.
func when(v any, c tables.Column, to translate.Database) (any, error) {
	t, ok := toTime(v)
	if !ok {
		return nil, fmt.Errorf("tablecopy: %s: %v is not a date", c.Name, v)
	}
	if c.Kind == tables.Date {
		t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	}
	if to == translate.SQLite {
		if c.Kind == tables.Date {
			return t.Format("2006-01-02"), nil
		}
		return t.Format("2006-01-02 15:04:05.999999"), nil
	}
	return t, nil
}

func truth(v any, to translate.Database) (any, error) {
	var b bool
	switch x := v.(type) {
	case bool:
		b = x
	case int64:
		b = x != 0
	case string:
		b = x == "1" || strings.EqualFold(x, "true") || strings.EqualFold(x, "t")
	default:
		return nil, fmt.Errorf("tablecopy: %v is not a boolean", v)
	}
	if to == translate.SQLite || to == translate.MySQL {
		return map[bool]int64{true: 1}[b], nil
	}
	return b, nil
}

func whole(v any) (any, error) {
	switch x := v.(type) {
	case int64:
		return x, nil
	case string:
		return strconv.ParseInt(x, 10, 64)
	case float64:
		return int64(x), nil
	}
	return strconv.ParseInt(fmt.Sprint(v), 10, 64)
}

func real(v any) (any, error) {
	switch x := v.(type) {
	case float64:
		return x, nil
	case string:
		return strconv.ParseFloat(x, 64)
	}
	return strconv.ParseFloat(fmt.Sprint(v), 64)
}

// decimal keeps an exact value as text, which every target parses exactly;
// a float would round a sum of money. SQLite has no exact type, so it gets
// the nearest real.
func decimal(v any, c tables.Column, to translate.Database) (any, error) {
	s := fmt.Sprint(v)
	if f, ok := v.(float64); ok {
		s = strconv.FormatFloat(f, 'f', -1, 64)
	}
	if to == translate.SQLite {
		return strconv.ParseFloat(s, 64)
	}
	return s, nil
}
