// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ReportCheck is one report rendered on both sources, compared.

package move

// ReportCheck is one report rendered on both sources, compared block by
// block.
type ReportCheck struct {
	Report string       `json:"report"`
	Title  string       `json:"title"`
	Blocks []BlockCheck `json:"blocks"`
	// Problem is a report that did not render on one side, and why.
	Problem string `json:"problem,omitempty"`
}

// Same reports whether every block agreed.
func (c ReportCheck) Same() bool {
	if c.Problem != "" {
		return false
	}
	for _, b := range c.Blocks {
		if !b.Same {
			return false
		}
	}
	return true
}
