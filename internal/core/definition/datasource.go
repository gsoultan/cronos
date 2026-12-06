// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// DataSource is a connection cronos may read through.

package definition

// DataSource is a connection cronos may read through.
//
// Held separately from datasets so credentials live in one place: a dataset
// names a source, and only the source knows the DSN. Rotating a password is
// then one edit rather than one per query.
type DataSource struct {
	Name string `json:"name" yaml:"name"`
	// Title is what a person calls it. The name is an identifier — stable,
	// referenced by other definitions, awkward to change once anything points
	// at it — and those are two different jobs for one string to hold.
	Title       string            `json:"title,omitempty" yaml:"title,omitempty"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
	Labels      map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`

	// Driver selects the adapter: postgres, mysql, sqlserver, sqlite,
	// object-store, google-sheets, synology-office.
	Driver string `json:"driver" yaml:"driver"`
	/*
	   Worker is the worker that reaches this source, when the platform cannot.

	   A database on Mulford's own network answers the worker in that network
	   and nothing else. Naming the worker here is what makes it usable: the
	   platform compiles each query as it always does and the worker runs it
	   where the database is, so previewing, testing and rendering on the
	   platform work against a source it will never see. Viewers at that
	   worker's addresses are answered straight from the source.

	   A source reached through a worker cannot be joined with another source
	   in one dataset: the join would have to happen somewhere both are.
	*/
	Worker string `json:"worker,omitempty" yaml:"worker,omitempty"`
	// DSN is how to connect. ${secret:name} is resolved at load, never stored
	// expanded and never returned by the management API.
	DSN string `json:"dsn,omitempty" yaml:"dsn,omitempty"`

	// Object stores are addressed rather than connected to.
	URI    string `json:"uri,omitempty" yaml:"uri,omitempty"`
	Format string `json:"format,omitempty" yaml:"format,omitempty"`
	Region string `json:"region,omitempty" yaml:"region,omitempty"`
	/*
	   Endpoint is the object store to talk to, when it is not the cloud's own.

	   `http://minio.internal:9000`, scheme included — it decides TLS, and a
	   host with no scheme is a deployment guessing on somebody's behalf about
	   whether their data crosses the network in clear.

	   Empty means AWS, or whichever provider the scheme implies. An S3 API is
	   not the same thing as Amazon: MinIO, Ceph and every appliance that
	   speaks it are the deployments that have a lake on-premises, and without
	   this their requests go to Amazon instead and come back empty — which
	   reads as a lake with nothing in it rather than as a source that was
	   never reached.
	*/
	Endpoint    string `json:"endpoint,omitempty" yaml:"endpoint,omitempty"`
	Credentials string `json:"credentials,omitempty" yaml:"credentials,omitempty"`

	/*
	   Refresh is how old a spreadsheet's copy may get before a report reads
	   it again.

	   Only a spreadsheet has one. A database is asked at query time and is
	   always current; a spreadsheet is read whole into the engine, because
	   its API answers "give me the cells" and not a WHERE clause, and asking
	   for every cell on every tile of every report is how a dashboard spends
	   a project's Sheets quota by lunchtime. Empty is DefaultRefresh.
	*/
	Refresh Duration `json:"refresh,omitempty" yaml:"refresh,omitempty"`

	Pool   Pool   `json:"pool,omitzero" yaml:"pool,omitempty"`
	Limits Limits `json:"limits,omitzero" yaml:"limits,omitempty"`

	/*
	   SchemaChanges lets Cronos run a recommended fix on this database: an
	   index built online, statistics gathered again. Off unless set, and
	   only ever a fix an organization administrator asked for, one at a
	   time, written to the audit log. The credentials in the DSN still
	   decide what it can do; a read-only login stays read-only.
	*/
	SchemaChanges bool `json:"schemaChanges,omitempty" yaml:"schemaChanges,omitempty"`
}

// Federated reports whether reading this source means attaching it to a query
// engine rather than connecting to it directly.
//
// An object store holds files and a spreadsheet holds cells; neither has a
// catalogue to connect to, so both are read into the engine that federates.
func (d DataSource) Federated() bool { return d.Driver == "object-store" || d.Sheet() }

// Sheet reports whether this source is a spreadsheet, read whole and kept as
// tables rather than queried where it lives.
func (d DataSource) Sheet() bool {
	return d.Driver == DriverGoogleSheets || d.Driver == DriverSynologyOffice
}

// Heading is what a catalog puts in the list.
func (d DataSource) Heading() string {
	if d.Title != "" {
		return d.Title
	}
	return d.Name
}
