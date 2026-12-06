// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Documents reads a definition as its author wrote it.

package move

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/principal"
)

// Documents reads a definition as its author wrote it, so a move changes
// only what it must of it.
type Documents interface {
	Get(ctx context.Context, pr principal.Principal, kind, name string) ([]byte, error)
}
