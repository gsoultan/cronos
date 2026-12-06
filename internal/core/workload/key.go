// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Key is what one hourly rollup counts: a statement, from one source, for one caller.

package workload

import "time"

// Key is what one rollup counts.
//
// The hour is part of it so a rollup is final once its hour has passed: two
// replicas writing the same key add to it rather than racing to replace it,
// and a week is 168 keys per statement rather than one row per execution.
type Key struct {
	Org         string
	Project     string
	Source      string
	Fingerprint string
	Report      string
	Block       string
	Origin      Origin
	Hour        time.Time
}

// KeyOf is the rollup a sample belongs to.
func KeyOf(s Sample) Key {
	o := s.Labels.Origin
	if o == "" {
		o = Unknown
	}
	return Key{
		Org: s.Org, Project: s.Project, Source: s.Source,
		Fingerprint: Fingerprint(s.Statement),
		Report:      s.Labels.Report, Block: s.Labels.Block, Origin: o,
		Hour: s.Started.UTC().Truncate(time.Hour),
	}
}
