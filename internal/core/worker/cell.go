// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Cell carries one database value across the wire as the type it was.

package worker

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"time"
)

/*
Cell is one value, tagged with its type.

JSON alone would turn every number into a float64 — an invoice id of
9007199254740993 arrives one less — and every time into a string a chart
cannot put on a time axis. A report rendered from relayed rows must read the
same as one rendered from the database next door, so a value travels as its
kind and its text and is read back as the type it left as.
*/
type Cell struct {
	T string `json:"t"`
	V string `json:"v,omitempty"`
}

// Cell kinds.
const (
	cellNull  = "n"
	cellInt   = "i"
	cellFloat = "f"
	cellText  = "s"
	cellBytes = "x"
	cellBool  = "b"
	cellTime  = "t"
)

// CellOf tags a value a driver returned.
func CellOf(v any) Cell {
	switch x := v.(type) {
	case nil:
		return Cell{T: cellNull}
	case int64:
		return Cell{T: cellInt, V: strconv.FormatInt(x, 10)}
	case int:
		return Cell{T: cellInt, V: strconv.Itoa(x)}
	case int32:
		return Cell{T: cellInt, V: strconv.FormatInt(int64(x), 10)}
	case float64:
		return Cell{T: cellFloat, V: strconv.FormatFloat(x, 'g', -1, 64)}
	case float32:
		return Cell{T: cellFloat, V: strconv.FormatFloat(float64(x), 'g', -1, 32)}
	case string:
		return Cell{T: cellText, V: x}
	case []byte:
		return Cell{T: cellBytes, V: base64.StdEncoding.EncodeToString(x)}
	case bool:
		return Cell{T: cellBool, V: strconv.FormatBool(x)}
	case time.Time:
		return Cell{T: cellTime, V: x.Format(time.RFC3339Nano)}
	}
	return Cell{T: cellText, V: fmt.Sprint(v)}
}

// Value is the cell as the type it left as.
func (c Cell) Value() (any, error) {
	switch c.T {
	case cellNull:
		return nil, nil
	case cellInt:
		return strconv.ParseInt(c.V, 10, 64)
	case cellFloat:
		return strconv.ParseFloat(c.V, 64)
	case cellText:
		return c.V, nil
	case cellBytes:
		return base64.StdEncoding.DecodeString(c.V)
	case cellBool:
		return strconv.ParseBool(c.V)
	case cellTime:
		return time.Parse(time.RFC3339Nano, c.V)
	}
	return nil, fmt.Errorf("%w: a cell of kind %q", ErrInvalid, c.T)
}
