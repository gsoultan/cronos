// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for rows.go and the parameters in driver.go.

package bigquery

import (
	"database/sql/driver"
	"errors"
	"io"
	"math/big"
	"testing"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"google.golang.org/api/iterator"
)

// pages is a result of fixed rows.
type pages struct{ rows [][]bigquery.Value }

func (p *pages) Next(dst any) error {
	if len(p.rows) == 0 {
		return iterator.Done
	}
	*dst.(*[]bigquery.Value) = p.rows[0]
	p.rows = p.rows[1:]
	return nil
}

// The first row, read early for its schema, is still the first row given.
func TestRowsGiveTheFirstRowFirst(t *testing.T) {
	r := &rows{it: &pages{rows: [][]bigquery.Value{{"b"}}}, cols: []string{"x"},
		first: []bigquery.Value{"a"}}
	var got []driver.Value
	dest := make([]driver.Value, 1)
	for r.Next(dest) == nil {
		got = append(got, dest[0])
	}
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("rows = %v", got)
	}
	if err := r.Next(dest); !errors.Is(err, io.EOF) {
		t.Fatalf("after the end: %v", err)
	}
}

// BigQuery's own types become the ones every other database gives.
func TestValuesAreTheOnesOtherDatabasesGive(t *testing.T) {
	day := civil.Date{Year: 2026, Month: 7, Day: 1}
	if v := value(day); v != time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC) {
		t.Errorf("a DATE is %v", v)
	}
	if v := value(big.NewRat(5, 2)); v != 2.5 {
		t.Errorf("a NUMERIC is %v", v)
	}
	if v := value([]bigquery.Value{int64(1), int64(2)}); v != "[1 2]" {
		t.Errorf("a repeated field is %v", v)
	}
	if v := value(int64(7)); v != int64(7) {
		t.Errorf("an INT64 is %v", v)
	}
}

// A date filter's value is sent as a DATE, and other text as text.
func TestADateIsSentAsADate(t *testing.T) {
	if p, ok := param("2026-07-01").(civil.Date); !ok || p.Day != 1 {
		t.Fatalf("a date is %T %v", param("2026-07-01"), param("2026-07-01"))
	}
	if p := param("EMEA"); p != "EMEA" {
		t.Fatalf("text is %v", p)
	}
	if p := param("2026-13-45"); p != "2026-13-45" {
		t.Fatalf("a date that is not one is %v", p)
	}
}
