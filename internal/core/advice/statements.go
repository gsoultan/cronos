// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The separate statements a fix runs as, and whether Cronos may run them.

package advice

import "strings"

// Statements is the fix's SQL as the statements it is run as, one at a time:
// a driver sends one statement per call, and ClickHouse's fixes are two.
func (f Fix) Statements() []string {
	var out []string
	for _, part := range strings.Split(f.SQL, ";") {
		var lines []string
		for _, l := range strings.Split(part, "\n") {
			if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "--") {
				lines = append(lines, l)
			}
		}
		if s := strings.TrimSpace(strings.Join(lines, "\n")); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// Runnable says Cronos may run the fix itself, where a database allows it:
// statements written to run without blocking writers, and never a migration
// script, which is reviewed and run by a person in steps.
func (f Fix) Runnable() bool {
	return f.SQL != "" && f.Online && !f.Script
}
