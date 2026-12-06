// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Errors that package duckdb returns.

package duckdb

import "errors"

/*
ErrNotBuilt is what federation is without the build tag.

A sentinel and not a missing package: the registry imports this package in
every build and asks for a federation whenever a dataset needs one, so the
answer in a pure-Go build has to be an error somebody can read — and one the
registry can recognise, to say `-tags duckdb` rather than to report a mount
that failed for reasons nobody can act on.
*/
var ErrNotBuilt = errors.New(
	"duckdb: this build has no federation — rebuild with -tags duckdb")

/*
ErrStale is a spreadsheet that could not be read again, whose last copy is
still being served.

Not a failure of the report: a sheet that was readable five minutes ago and is
not now — Google's quota, a network blip — answers from what it held, and the
caller logs this rather than failing every report over a spreadsheet for the
length of the outage.
*/
var ErrStale = errors.New("duckdb: a spreadsheet could not be refreshed and serves its last copy")
