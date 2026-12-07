// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Finding, checking and offering a newer cronos.

/*
Package update is the use case behind Platform › Updates.

This piece finds out: it asks the feed which releases exist, picks the newest
one that is newer than the running build and carries its proof, checks that
proof, and remembers what it found and what the Owner chose. Installing is
other pieces' work; nothing here writes a binary or touches the schema.

Checking proves the signature before the page shows "available", rather than
at install time only, because "v2.2.0 is available" next to an Update button
is a claim, and the one it has to be true about is that pressing the button
will install something genuine.
*/
package update
