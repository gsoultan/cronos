// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Changer runs a fix on the database behind a project's source.

package workload

import "context"

/*
Changer runs a fix's statements on the database behind one of a project's
sources, where that source allows it.

Allowing it is the source's own setting, made by whoever administers its
definition, and off unless they turn it on: Cronos reading a database is what
it was given credentials for, and changing one is not.
*/
type Changer interface {
	// MayChange says the source allows Cronos to change its database's schema.
	MayChange(org, project, source string) bool
	// Change runs one statement there.
	Change(ctx context.Context, org, project, source, statement string) error
}

// Remeasurer is the recorder, as a fix being made needs it: what has run so
// far written down, so the fix is measured from there, and the statements it
// was for planned again on their next run.
type Remeasurer interface {
	Flush(ctx context.Context) error
	Again(org, project, source, fingerprint string)
}
