// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Check is one thing a rule looked at, and what it found.

package advice

// Check is one thing a rule looked at, and what it found. Passed says the
// finding held; a check that did not pass is how a rule says what it ruled out.
type Check struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
}
