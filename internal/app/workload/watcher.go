// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Watcher is told about each query a timed executor ran, plan and all.

package workload

import (
	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// Watcher is offered each query a timed executor ran, with its compiled plan
// and the inspector that can read that plan. A sink that is also a Watcher —
// a Recorder with inspections attached — is offered every one.
type Watcher interface {
	Offer(s workload.Sample, p query.Plan, in Inspector)
}
