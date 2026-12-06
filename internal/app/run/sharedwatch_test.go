// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A hook for tests outside the package to see who waits on a shared query.

package run

// Waiting counts the screens waiting on queries in flight, so a test can wait
// for one to join rather than guess how long that takes.
func (s *Service) Waiting() int {
	s.shared.mu.Lock()
	defer s.shared.mu.Unlock()
	n := 0
	for _, f := range s.shared.flights {
		n += f.watchers
	}
	return n
}
