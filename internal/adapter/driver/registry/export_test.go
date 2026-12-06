// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Test access to the registry's sweep.

package registry

import "time"

// SweepEvery shortens how often the sweep looks, before anything has started
// it, so a test need not wait fifteen seconds for it.
func SweepEvery(r *Registry, d time.Duration) { r.sweepEvery = d }
