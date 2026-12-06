// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a deployment with no database store mounts no performance route.

package boot

import "testing"

func TestNoStoreMeansNoPerformanceReader(t *testing.T) {
	if r := workloadReader(nil); r != nil {
		t.Fatalf("a nil store gave a reader %#v, which the server would mount", r)
	}
}
