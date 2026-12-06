// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Publisher stores a definition if nobody changed it meanwhile.

package move

import (
	"context"

	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// Publisher stores a definition if it is still at the version expected.
type Publisher interface {
	PublishIf(ctx context.Context, raw []byte, pr principal.Principal, expect string) (publish.Result, error)
}
