// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Dot is one of a beeswarm's dots: a ranked group of a category's rows.

package run

// Dot is one of a beeswarm's dots: a ranked group of a category's rows, at
// their mean, and how many rows it stands for — one each where the category
// has a hundred rows or fewer, a hundredth of them where it has more.
type Dot struct {
	At   float64 `json:"at"`
	Rows int     `json:"rows"`
}
