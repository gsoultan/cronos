// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Model answers one prompt with text.

package explain

import "context"

// Model answers one prompt with text. A provider adapter implements it.
type Model interface {
	Complete(ctx context.Context, p Prompt) (string, error)
}
