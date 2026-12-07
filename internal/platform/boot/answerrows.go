// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// answerRows reads a worker's answer as the rows a local query would return.

package boot

import (
	"fmt"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// answerRows is a relayed answer, read a row at a time. Every caller in run
// scans into *any, which is what a local driver's rows give it too.
type answerRows struct {
	answer worker.Answer
	at     int
	err    error
}

func newAnswerRows(a worker.Answer) *answerRows { return &answerRows{answer: a, at: -1} }

func (r *answerRows) Columns() ([]string, error) { return r.answer.Columns, nil }

func (r *answerRows) Next() bool {
	if r.err != nil || r.at+1 >= len(r.answer.Rows) {
		return false
	}
	r.at++
	return true
}

func (r *answerRows) Scan(dest ...any) error {
	if r.at < 0 || r.at >= len(r.answer.Rows) {
		return fmt.Errorf("relay: Scan called without a row")
	}
	row := r.answer.Rows[r.at]
	if len(dest) != len(row) {
		return fmt.Errorf("relay: %d destinations for %d columns", len(dest), len(row))
	}
	for i, cell := range row {
		v, err := cell.Value()
		if err != nil {
			r.err = err
			return err
		}
		into, ok := dest[i].(*any)
		if !ok {
			return fmt.Errorf("relay: cannot scan into %T", dest[i])
		}
		*into = v
	}
	return nil
}

func (r *answerRows) Err() error   { return r.err }
func (r *answerRows) Close() error { return nil }
