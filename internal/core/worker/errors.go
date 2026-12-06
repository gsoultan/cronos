// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Errors that package worker returns.

package worker

import "errors"

var (
	// ErrNotFound is a worker that does not exist, or no longer does.
	ErrNotFound = errors.New("worker: no such worker")
	// ErrExists is a second worker under a name already taken.
	ErrExists = errors.New("worker: a worker by that name exists")
	// ErrHostTaken is an address another project already answers at.
	ErrHostTaken = errors.New("worker: that address belongs to another project")
	// ErrEnrollment is an enrollment token that is wrong, spent or expired.
	// One error for all three, so the endpoint does not say which.
	ErrEnrollment = errors.New("worker: that enrollment token is not valid")
	// ErrKey is a worker key that opens nothing: wrong, or revoked.
	ErrKey = errors.New("worker: that key is not valid")
	// ErrInvalid is a worker or an address that fails validation.
	ErrInvalid = errors.New("worker: invalid")
)
