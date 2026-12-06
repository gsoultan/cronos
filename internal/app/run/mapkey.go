// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// MapKey is one entry of a map's categorical legend: a colour slot and what it
// stands for.

package run

// MapKey is one entry of a map's categorical legend: a colour slot and what
// it stands for.
type MapKey struct {
	Label string `json:"label"`
	Slot  int    `json:"slot"`
}
