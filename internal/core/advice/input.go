// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Input is what an audit reads: a window's statements and their latest plans.

package advice

import (
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// Input is what an audit reads.
type Input struct {
	// Days is the window Queries covers, to turn runs into runs a week.
	Days    int
	Queries []workload.Query
	// Plans are the latest inspections, any statement's; each query finds
	// its own by project, source and fingerprint.
	Plans []workload.Inspection
	// Now is when the audit runs, for how old statistics are.
	Now time.Time
}

func (in Input) plans() map[string]workload.Inspection {
	out := make(map[string]workload.Inspection, len(in.Plans))
	for _, p := range in.Plans {
		out[workload.StatementID(p.Project, p.Source, p.Fingerprint)] = p
	}
	return out
}
