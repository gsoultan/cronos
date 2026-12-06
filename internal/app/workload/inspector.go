// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Inspector is an executor that can say how its database would run a plan.

package workload

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// Inspector says how a database would run a plan, without running it. An
// executor over a database whose plans Cronos can read is one.
type Inspector interface {
	Inspect(ctx context.Context, p query.Plan) (workload.Inspection, error)
}
