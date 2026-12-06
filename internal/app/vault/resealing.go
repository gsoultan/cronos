// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Resealing is what rotating the secrets key needs of the store: every sealed
// value, across every project, and a way to replace one only if nobody changed
// it in the meantime.

package vault

import "context"

// Resealing is what rotating the secrets key needs of the store: every sealed
// value, across every project, and a way to replace one only if nobody changed
// it in the meantime.
type Resealing interface {
	AllSecrets(ctx context.Context) ([]Stored, error)
	Reseal(ctx context.Context, s Stored, was []byte) (bool, error)
}
