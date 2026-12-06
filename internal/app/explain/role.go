// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Role says who said a Message.

package explain

// Role says who said a Message.
type Role string

const (
	// RoleUser is the reader.
	RoleUser Role = "user"
	// RoleAssistant is an earlier answer, as the reader was shown it.
	RoleAssistant Role = "assistant"
)
