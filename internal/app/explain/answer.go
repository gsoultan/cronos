// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Answer is the explanation, and what it was about.

package explain

// Answer is the explanation, and what it was about.
type Answer struct {
	Text string `json:"text"`
	// Block echoes the block explained, so a panel that sent two requests
	// knows which answer is which.
	Block *int `json:"block,omitempty"`
}
