// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Which statements a fix made is measured by after.

package advice

import "github.com/gsoultan/cronos/internal/core/workload"

/*
measures says whether a statement's runs are the fix's to measure. For most
fixes, the statements it was for: an index serves the same statement faster.
A summary is different: the report is pointed at it and runs new statements,
so those count too, any its reports run that they had not run before.
*/
func (a Applied) measures() func(id string, r workload.Rollup) bool {
	mine := map[string]bool{}
	for _, id := range a.Statements() {
		mine[id] = true
	}
	if a.Kind != Summary {
		return func(id string, _ workload.Rollup) bool { return mine[id] }
	}
	known := map[string]bool{}
	for _, id := range a.Known {
		known[id] = true
	}
	return func(id string, r workload.Rollup) bool {
		if mine[id] {
			return true
		}
		for _, s := range a.Projects {
			if s.Project == r.Project && s.Source == r.Source && contains(s.Reports, r.Report) {
				return !known[id]
			}
		}
		return false
	}
}
