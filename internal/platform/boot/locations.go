// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Which physical database each served project's sources read.

package boot

import (
	"context"
	"fmt"
)

// locations names the database behind a project's source, for the projects
// this process serves. The map is built at boot and only read after, so it is
// shared without a lock; a project it does not serve has no location, and its
// advice stands apart rather than being merged on a guess.
type locations map[tenant]*runtime

// Locate is the database org's project reads through source, or "".
func (l locations) Locate(org, project, source string) string {
	if rt := l.serving(org, project); rt != nil && rt.locate != nil {
		return rt.locate(source)
	}
	return ""
}

// MayChange says org's project's source allows schema changes.
func (l locations) MayChange(org, project, source string) bool {
	rt := l.serving(org, project)
	return rt != nil && rt.mayChange != nil && rt.mayChange(source)
}

// Change runs a fix's statement on org's project's source.
func (l locations) Change(ctx context.Context, org, project, source, statement string) error {
	rt := l.serving(org, project)
	if rt == nil || rt.change == nil {
		return fmt.Errorf("%s/%s is not served here", org, project)
	}
	return rt.change(ctx, source, statement)
}

// serving is the runtime that answers as org's project, or nil.
func (l locations) serving(org, project string) *runtime {
	for _, rt := range l {
		if o, p := rt.serving(); o == org && p == project {
			return rt
		}
	}
	return nil
}
