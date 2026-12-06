// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Keeper stores a credential sealed, for the project the principal edits.

package publish

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
Keeper stores a credential sealed, for the project the principal edits.

What a datasource's username and password go into when they arrive written
into its connection string. The project's vault is the one there is
(vault.Service); declared here because publishing is what needs it.
*/
type Keeper interface {
	// Available reports whether anything can be stored: a deployment with no
	// secrets key, or no database, has nowhere sealed to put one.
	Available() bool
	Set(ctx context.Context, pr principal.Principal, name, value string) error
}
