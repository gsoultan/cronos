// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Errors that package run returns.

package run

import "errors"

var (
	// ErrNotRenderable means the report has no output a caller can be shown.
	ErrNotRenderable = errors.New("run: report has no such output")
	// ErrPinned means the caller tried to change a parameter the report fixed.
	// Reported rather than ignored: a caller shown a report that does not match
	// what they asked for should be told why.
	ErrPinned = errors.New("run: parameter is pinned by the report")
	// ErrExecute wraps whatever the database said. The message reaches an
	// operator's log; what a caller sees is decided at the edge, because a
	// driver error names tables.
	ErrExecute = errors.New("run: execute")
	// ErrNotAMap means a view was asked of something that is not a large map:
	// a block that is not one, or a view that is not on the globe.
	ErrNotAMap = errors.New("run: not a map that can be viewed")
)
