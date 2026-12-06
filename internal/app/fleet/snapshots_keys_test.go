// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that each organization's worker keys are its own and the same on every
// worker.

package fleet

import (
	"bytes"
	"testing"
)

func TestEachOrganizationsWorkerKeysAreItsOwnAndNotThePlatforms(t *testing.T) {
	root := []byte("platform-signing-key-0123456789abcdef")
	s := (&Snapshots{}).WithKeys(root)
	mulford, again, impack := s.keysOf("mulford"), s.keysOf("mulford"), s.keysOf("impack")
	switch {
	case *mulford != *again:
		t.Fatal("two workers serving Mulford would sign with different keys")
	case mulford.Signing == impack.Signing || mulford.Embed == impack.Embed:
		t.Fatal("Mulford's workers would accept Impack's sessions")
	case mulford.Signing == mulford.Embed:
		t.Fatal("a session key doubles as an embed key")
	case bytes.Contains([]byte(mulford.Signing+mulford.Embed), root):
		t.Fatal("the platform's key is sent to a worker")
	}
	if (&Snapshots{}).keysOf("mulford") != nil {
		t.Fatal("keys sent with nothing to derive them from")
	}
}
