// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Lifted is one credential taken out of a datasource's text so it can be kept
// sealed instead: the name it is to be stored under, and the value.

package definition

// Lifted is one credential taken out of a datasource's text so it can be kept
// sealed instead: the name it is to be stored under, and the value.
//
// The value is exactly what ${secret:Secret} has to resolve to for the
// datasource to connect as it did before — percent-decoded where the reference
// left behind is a |url one, and as written everywhere else.
type Lifted struct {
	// Part is what it was: "user", "password" or "credentials".
	Part   string
	Secret string
	Value  string
}

// Secretive reports whether the value is one an error must never carry: a
// password or a key, as opposed to the name of an account.
func (l Lifted) Secretive() bool { return l.Part != "user" }
