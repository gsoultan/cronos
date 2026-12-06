// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Use names a definition that reads a secret.

package vault

// Use names a definition that reads a secret.
type Use struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}
