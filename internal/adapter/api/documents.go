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
