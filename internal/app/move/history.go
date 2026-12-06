// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// History reads a definition as it was at an earlier version.

package move

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/principal"
)

// History reads a definition as it was at an earlier version: what an undo
// puts back. Only a database-backed store keeps one.
type History interface {
	AtVersion(ctx context.Context, pr principal.Principal, kind, name, version string) ([]byte, error)
}
