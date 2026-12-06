// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Sealer encrypts a value bound to where it belongs, and opens it again.

package vault

// Sealer encrypts a value bound to where it belongs, and opens it again.
// secret.Sealer is the one there is.
type Sealer interface {
	Seal(value string, bound ...string) []byte
	Open(sealed []byte, bound ...string) (string, error)
	Stale(sealed []byte) bool
}
