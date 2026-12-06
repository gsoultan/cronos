// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for hidden.go.

package registry

import (
	"errors"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/platform/secret"
)

// A driver that quotes its DSN back — DuckDB does, and so does any driver
// that fails to parse one — does not carry the password to the Test button.
func TestADriversErrorDoesNotCarryThePassword(t *testing.T) {
	dsn := "postgres://report:s3cr%40t@db/wh"
	err := secret.Redact(errors.New(`cannot open "`+dsn+`": password s3cr@t rejected`),
		hidden("wh", "postgres", dsn)...)
	if strings.Contains(err.Error(), "s3cr") {
		t.Errorf("still says %v", err)
	}
	if !strings.Contains(err.Error(), "report") {
		t.Errorf("lost the account name, which is what somebody fixing it needs: %v", err)
	}
}
