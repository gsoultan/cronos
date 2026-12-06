// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Errors that package move returns.

package move

import "errors"

var (
	// ErrForbidden is a caller who may not move a project's sources: it
	// writes into a database, which is an administrator's decision.
	ErrForbidden = errors.New("move: forbidden")
	// ErrSource is a source that cannot be moved from or to.
	ErrSource = errors.New("move: unusable source")
	// ErrRefused is a move refused because a report would not render after
	// it, or a tuning a target cannot be given.
	ErrRefused = errors.New("move: refused")
	// ErrNoHistory is an undo where definitions keep no earlier versions.
	ErrNoHistory = errors.New("move: no earlier versions are kept")
	// ErrStale is a dataset changed since the move was planned.
	ErrStale = errors.New("move: changed since it was planned")
)
