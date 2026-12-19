// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// rows reads a query's result as database/sql rows.

package bigquery

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"math/big"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"google.golang.org/api/iterator"
)

// result is what rows reads from: a RowIterator, or a stand-in for one.
type result interface {
	Next(dst any) error
}

// rows streams a result a page at a time, as the client fetches it.
type rows struct {
	it    result
	cols  []string
	first []bigquery.Value
	done  bool
}

/*
newRows reads the first row before anything asks for one.

The schema is only known once a row has been asked for: on the fast path the
client takes for a short query, the iterator learns it from the first page.
Columns is asked first, so the first row is fetched here and kept.
*/
func newRows(it *bigquery.RowIterator) (*rows, error) {
	r := &rows{it: it}
	if err := it.Next(&r.first); errors.Is(err, iterator.Done) {
		r.done = true
	} else if err != nil {
		return nil, err
	}
	for _, f := range it.Schema {
		r.cols = append(r.cols, f.Name)
	}
	return r, nil
}

func (r *rows) Columns() []string { return r.cols }
func (r *rows) Close() error      { r.done = true; return nil }

func (r *rows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	vals := r.first
	r.first = nil
	if vals == nil {
		if err := r.it.Next(&vals); errors.Is(err, iterator.Done) {
			r.done = true
			return io.EOF
		} else if err != nil {
			return err
		}
	}
	for i := range dest {
		if i < len(vals) {
			dest[i] = value(vals[i])
		}
	}
	return nil
}

/*
value is a BigQuery value as one database/sql carries.

A DATE and a DATETIME become a time.Time at midnight UTC, as a date from the
other databases does, so a chart labels its buckets the same way. NUMERIC is a
float64, which is what every reader downstream draws or sums with; BIGNUMERIC
beyond a float's range is not a figure anybody charts. Anything nested is
written out as text: a report shows it, and nothing downstream reads into it.
*/
func value(v bigquery.Value) driver.Value {
	switch x := v.(type) {
	case nil, int64, float64, bool, string, []byte, time.Time:
		return x
	case civil.Date:
		return x.In(time.UTC)
	case civil.DateTime:
		return x.In(time.UTC)
	case civil.Time:
		return x.String()
	case *big.Rat:
		if x == nil {
			return nil
		}
		f, _ := x.Float64()
		return f
	}
	return fmt.Sprint(v)
}
