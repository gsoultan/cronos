// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Errors that package document returns.

package document

import "errors"

// ErrInvalid marks a document the renderer refuses rather than
// typesets. Separate from a compile failure on purpose: this one is the
// caller's bug and the message says which field, whereas a compile failure is
// the typesetter's report about source it was given.
var ErrInvalid = errors.New("document: invalid")
