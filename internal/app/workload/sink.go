// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Sink is where a timed executor sends what it measured.

package workload

import "github.com/gsoultan/cronos/internal/core/workload"

// Sink is where a timed executor sends what it measured. A Recorder.
type Sink interface {
	Record(s workload.Sample)
}
