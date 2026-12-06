// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// counted counts the rows a timed query returns and reports it when closed.

package workload

import (
	"strings"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// counted counts rows as they stream and sends the sample once, on Close.
//
// One increment per row and nothing else: no allocation, no clock read, no
// lock. The data plane's rule, and the reason the clock is read at Close.
type counted struct {
	run.Rows
	sample workload.Sample
	plan   query.Plan
	timed  *Timed
	closed bool
}

func (c *counted) Next() bool {
	if c.Rows.Next() {
		c.sample.Rows++
		return true
	}
	return false
}

func (c *counted) Close() error {
	err := c.Rows.Close()
	if c.closed {
		return err
	}
	c.closed = true
	c.sample.Took = c.timed.now().Sub(c.sample.Started)
	if rerr := c.Rows.Err(); rerr != nil {
		c.sample.Capped = strings.Contains(rerr.Error(), "too many rows")
		c.sample.Failed = !c.sample.Capped
		c.sample.TimedOut = timedOut(rerr)
	}
	c.timed.report(c.sample, c.plan)
	return err
}
