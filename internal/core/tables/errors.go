// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Errors that package tables returns.

package tables

import "errors"

// ErrUnsupported marks a target a table cannot be copied into.
var ErrUnsupported = errors.New("tables: unsupported")

// ErrNoTable is a table a database has no such name for.
var ErrNoTable = errors.New("tables: no such table")
