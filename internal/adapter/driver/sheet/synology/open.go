// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Choosing how a Synology Office source is read.

package synology

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
	"github.com/gsoultan/cronos/internal/core/definition"
)

// Reader reads a spreadsheet's tabs, and signs out when done.
type Reader interface {
	Tabs(ctx context.Context) ([]sheet.Tab, error)
	Close() error
}

/*
Open is the reader for the source: through the Spreadsheet API container when
its credentials name one, and through Synology Drive when they do not.

The choice is the credential's, sealed with the password, rather than a field
of the definition: which server the password is sent to is the choice.
*/
func Open(src definition.DataSource, hc *http.Client) (Reader, error) {
	account, err := definition.ParseSynologyAccount(src.Credentials)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", src.Name, err)
	}
	if account.API == "" {
		return NewDrive(src, hc)
	}
	return New(src, hc)
}
