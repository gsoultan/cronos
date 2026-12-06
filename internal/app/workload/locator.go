// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Locator names the physical database behind a project's source.

package workload

// Locator names the physical database a project's source reads, by driver,
// host and database and never by credentials, so that two projects reading
// one database can be told apart from two reading look-alikes. Empty is
// unknown, and the source is then treated as a database of its own.
type Locator interface {
	Locate(org, project, source string) string
}
