// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Verifier is what proves a checksum file came from the release workflow.

package update

// Verifier checks a release's SHA256SUMS against its signature file.
type Verifier interface {
	Verify(sums, bundle []byte, tag string) error
}
