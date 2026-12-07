// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Snapshot is what a worker is sent for one organization: the rows that let it
// serve that organization's projects, and nothing of any other.

package worker

/*
Protocol is the version of the snapshot a platform sends and a worker reads.

A worker sends the protocol it speaks with every sync, and the platform refuses
one it cannot serve rather than send rows the worker will misread. A platform
serves its own protocol and the one before it, so workers can be upgraded after
the platform rather than at the same moment.
*/
const Protocol = 1

// OldestProtocol is the oldest a platform still serves.
const OldestProtocol = 1

// Row is one table row, by column name. Values are strings, numbers, booleans
// or null; a binary column travels as a string, because the only binary column
// a snapshot carries is a definition's YAML.
type Row map[string]any

// Snapshot is one organization's share of the platform, as one worker may see
// it.
type Snapshot struct {
	Protocol int    `json:"protocol"`
	Org      string `json:"org"`
	// Projects are the projects of Org this worker serves. Only theirs are in
	// Tables.
	Projects []string `json:"projects"`
	// Tables are rows by table name, each table complete for this
	// organization's served projects: a row missing here is a row deleted.
	Tables map[string][]Row `json:"tables"`
	// Keys sign this organization's viewers' sessions and embed tokens on every
	// worker that serves it, so two workers behind one address accept each
	// other's sessions. The platform's own keys are never among them.
	Keys *OrgKeys `json:"keys,omitempty"`
	// Secrets are the projects' stored secrets, opened. The worker seals them
	// again under its own key; they cross the wire once, over TLS, and are never
	// written down in the clear.
	Secrets []Secret `json:"secrets"`
	// Digest names this exact content. A worker that already holds it is
	// answered 304 and sent nothing.
	Digest string `json:"digest"`
}

// Secret is one stored secret, opened for transfer.
type Secret struct {
	Project   string `json:"project"`
	Name      string `json:"name"`
	Value     string `json:"value"`
	UpdatedBy string `json:"updatedBy"`
}

// DefinitionsTable is the table whose change means the organization's process
// must load its definitions again; every other table is read per request.
const DefinitionsTable = "cronos_definitions"

// OrgKeys are one organization's keys on its workers.
type OrgKeys struct {
	Signing string `json:"signing"`
	Embed   string `json:"embed"`
}
