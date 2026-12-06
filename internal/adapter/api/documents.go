// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Documents renders a report's paginated output as the document a schedule
// would deliver, as whoever is asking.

package api

import (
	"context"

	"github.com/gsoultan/cronos/internal/app/burst"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// Documents renders a report's paginated output as the document a schedule
// would deliver, as whoever is asking.
type Documents interface {
	Statement(ctx context.Context, r definition.Report, output string,
		params map[string]any, pr principal.Principal) (burst.StatementResult, error)
}
