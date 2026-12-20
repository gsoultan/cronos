// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Validates a datasource: its driver, object store settings and limits.

package definition

import (
	"fmt"
	"regexp"
	"strings"
)

// drivers are the adapters this build can open a source with.
var drivers = map[string]bool{
	"postgres": true, "mysql": true, "clickhouse": true, "sqlite": true, "duckdb": true, "object-store": true,
	// Both names for the same product. "sqlserver" is what the driver
	// registers as; "mssql" is what most people type, and refusing it would be
	// a definition rejected for using the other of two correct words.
	"sqlserver": true, "mssql": true,
	// The two warehouses, through their vendors' own clients.
	"bigquery": true, "snowflake": true,
	DriverGoogleSheets: true, DriverSynologyOffice: true,
}

// workerName is how a worker is named on the platform.
var workerName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// formats are what an object store may hold.
var formats = map[string]bool{"parquet": true, "csv": true, "json": true}

// Validate reports every reason the datasource cannot be stored.
func (d DataSource) Validate() error {
	switch {
	case !slug.MatchString(d.Name):
		return fmt.Errorf("%w: name %q must be lowercase letters, digits and dashes", ErrInvalid, d.Name)
	case !drivers[d.Driver]:
		return fmt.Errorf("%w: source %q has driver %q, which this build cannot open",
			ErrInvalid, d.Name, d.Driver)
	case d.Worker != "" && (!workerName.MatchString(d.Worker) || d.Federated()):
		return fmt.Errorf("%w: source %q: worker %q must name a worker, and only a database is reached through one",
			ErrInvalid, d.Name, d.Worker)
	}
	if d.Sheet() {
		return d.validateSheet()
	}
	if d.Federated() {
		return d.validateObjectStore()
	}
	if d.DSN == "" {
		return fmt.Errorf("%w: source %q has no dsn", ErrInvalid, d.Name)
	}
	return d.validateLimits()
}

func (d DataSource) validateObjectStore() error {
	switch {
	case d.URI == "":
		return fmt.Errorf("%w: source %q has no uri", ErrInvalid, d.Name)
	case !formats[d.Format]:
		// Guessing from the extension is how a directory of .csv.gz gets read
		// as one enormous unparsed string.
		return fmt.Errorf("%w: source %q holds %q, want parquet, csv or json",
			ErrInvalid, d.Name, d.Format)
	}
	// Credentials are checked at save rather than at mount. A typo in a key
	// name reaches the object store as a request signed with nothing and comes
	// back as a 403, which reads like the key is wrong rather than unread.
	//
	// Unless the pairs are still inside a ${secret:…}, which is the whole
	// point of one: what shape they have is not knowable until something can
	// read the secret, so that check belongs where it is resolved.
	// An endpoint decides where the request goes and whether it is encrypted,
	// and a host with no scheme leaves the second one to the reader. Refused
	// here rather than defaulted, because defaulting it either sends a key
	// over plaintext or fails to reach a store that has no TLS, and both are
	// answers somebody should have given on purpose.
	if d.Endpoint != "" && !unresolved(d.Endpoint) {
		if !strings.HasPrefix(d.Endpoint, "http://") && !strings.HasPrefix(d.Endpoint, "https://") {
			return fmt.Errorf("%w: source %q has endpoint %q, which needs http:// or https://",
				ErrInvalid, d.Name, d.Endpoint)
		}
	}
	if d.Credentials != "" && d.Credentials != CredentialChain && !unresolved(d.Credentials) {
		if _, err := ParseCredentials(d.Credentials); err != nil {
			return fmt.Errorf("source %q: %w", d.Name, err)
		}
	}
	return d.validateLimits()
}

func (d DataSource) validateLimits() error {
	if d.Limits.MaxRows < 0 || d.Limits.StatementTimeout < 0 {
		return fmt.Errorf("%w: source %q has a negative limit", ErrInvalid, d.Name)
	}
	if d.Pool.MaxOpen < 0 {
		return fmt.Errorf("%w: source %q has a negative pool size", ErrInvalid, d.Name)
	}
	return nil
}
