// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Which physical database each served project's sources read.

package boot

// locations names the database behind a project's source, for the projects
// this process serves. The map is built at boot and only read after, so it is
// shared without a lock; a project it does not serve has no location, and its
// advice stands apart rather than being merged on a guess.
type locations map[tenant]*runtime

// Locate is the database org's project reads through source, or "".
func (l locations) Locate(org, project, source string) string {
	for _, rt := range l {
		if o, p := rt.serving(); o == org && p == project && rt.locate != nil {
			return rt.locate(source)
		}
	}
	return ""
}
