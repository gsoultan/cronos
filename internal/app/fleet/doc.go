// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for fleet.

/*
Package fleet is the platform's side of its workers: adding one, enrolling the
machine, telling it what it serves, and recognising it when it calls.

Platform administration, so every operation here is unscoped and the caller
has already been checked by the API. What this package adds is the rule a
check at the door cannot hold: one address answers for one project, across
every worker, so a host given to Mulford on one worker cannot be given to
Impack on another.
*/
package fleet
