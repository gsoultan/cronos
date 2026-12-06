// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Statement is one normalized query shape, as seen from one source.

package workload

import "time"

// Statement is one normalized query shape, as seen from one source.
//
// Stored once per fingerprint rather than with every rollup: the text is the
// largest thing recorded and the one that never changes.
type Statement struct {
	Org         string
	Project     string
	Source      string
	Driver      string
	Fingerprint string
	// SQL is the normalized text. No literal survives normalization, so this
	// holds no value any report was asked about.
	SQL       string
	FirstSeen time.Time
	LastSeen  time.Time
}
