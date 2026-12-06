// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Message is one turn of a conversation.

package explain

// Message is one turn of a conversation.
type Message struct {
	Role Role
	Text string
}
