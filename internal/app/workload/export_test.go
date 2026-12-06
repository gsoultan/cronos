// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// What the external tests reach inside the package for.

package workload

// RunInPlace has s run fixes in the calling goroutine, so a test reads the
// outcome when Apply returns.
func RunInPlace(s *Service) { s.background = func(f func()) { f() } }
