// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Compiles the charts drawn from a number's quantiles to SQL.

package query

import (
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/core/definition"
)

// Quantiles is how many ranked groups a category's rows are read in: each a
// hundredth of them, or a row each where there are fewer than a hundred.
const Quantiles = 100

// MaxSpreads is the most categories a chart drawn from quantiles reads: a
// shape each, side by side or one under another, and past two dozen each is
// a sliver.
const MaxSpreads = 24

// quantileSQL reads a number's rows in ranked groups, a hundred to each
// category of x or to the whole set: each group's rows, least, greatest and
// mean value, in order. That is enough to draw a density's curve, a violin, a
// cumulative share or a swarm of dots, and it is what crosses the wire — a
// hundred rows a category, whether it holds a hundred rows or four million.
//
// The ranks are the box plot's (boxSQL): a row number and a count over each
// category, ordered by the number. A row's group is how far up the ranks it
// sits, in hundredths, so every group holds the same share of its category's
// rows, give or take one.
func (b Builder) quantileSQL(ds definition.Dataset, blk definition.Block, inner string) (string, error) {
	v, err := numberColumn(ds, blk.Y.Field, string(blk.Chart)+" chart")
	if err != nil {
		return "", err
	}
	x, err := b.boxBucket(ds, blk)
	if err != nil {
		return "", err
	}
	part, bucket, carry := "", "", ""
	if x != "" {
		part, bucket, carry = "PARTITION BY "+x+" ", x+" AS bucket, ", "r.bucket, "
	}
	ranked := fmt.Sprintf("SELECT %s%s AS v, ROW_NUMBER() OVER (%sORDER BY %s) AS i, "+
		"COUNT(*) OVER (%s) AS n\nFROM (\n%s\n) AS %s%s", bucket, v, part, v, strings.TrimSpace(part),
		inner, blockAlias, whereAll(append(filterOf(blk), v+" IS NOT NULL")))
	group := fmt.Sprintf("FLOOR((r.i - 1) * %d.0 / r.n)", Quantiles)
	top, tail := b.dialect.Limit(MaxSpreads*Quantiles + 1)
	return fmt.Sprintf("SELECT %s%s%s AS k, COUNT(*) AS m, MIN(r.v) AS lo, MAX(r.v) AS hi, AVG(r.v * 1.0) AS mean\n"+
		"FROM (\n%s\n) AS r\nGROUP BY %s%s\nORDER BY 1, 2%s", top, carry, group, ranked, carry, group, tail), nil
}
