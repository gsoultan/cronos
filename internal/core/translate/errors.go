// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Errors that package translate returns.

package translate

import "errors"

// ErrUnsupported marks a dialect, or a pair of them, translation does not
// cover.
var ErrUnsupported = errors.New("translate: unsupported")

// ErrUnreadable marks a statement that cannot be cut into tokens — an
// unterminated string, comment or quoted name.
var ErrUnreadable = errors.New("translate: unreadable statement")
