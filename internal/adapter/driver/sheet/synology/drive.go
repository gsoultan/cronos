// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Drive reads a Synology Office spreadsheet through DSM's own Synology Drive.

package synology

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
	"github.com/gsoultan/cronos/internal/adapter/driver/sheet/xlsx"
	"github.com/gsoultan/cronos/internal/core/definition"
)

// errSession is a session DSM no longer honours, which is worth one sign-in.
var errSession = errors.New("synology: DSM session ended")

/*
Drive reads one spreadsheet as one DSM account, by asking Synology Drive to
export it as .xlsx — what Drive's own Download does — and reading that.

Nothing to install on the NAS beyond Synology Office itself, which is why it
is the default. The price is a whole workbook per read rather than the cells
alone, which for a sheet a person keeps by hand is a few hundred kilobytes.

The DSM session is kept between reads, under the session name Synology Drive
signs in with, because only that one may export; Close ends it.
*/
type Drive struct {
	name, id string
	account  definition.SynologyAccount
	http     *http.Client

	mu     sync.Mutex
	sid    string
	fileID string
	file   string
}

// NewDrive is a Drive for the source's spreadsheet, or why there cannot be
// one. hc may be nil, for one bounded by the source's statement timeout.
func NewDrive(src definition.DataSource, hc *http.Client) (*Drive, error) {
	id, err := src.OfficeID()
	if err != nil {
		return nil, err
	}
	account, err := definition.ParseSynologyAccount(src.Credentials)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", src.Name, err)
	}
	if hc == nil {
		hc = &http.Client{Timeout: src.Limits.Timeout()}
	}
	return &Drive{name: src.Name, id: id, account: account, http: hc}, nil
}

// Tabs reads every tab of the spreadsheet, signing in again once if DSM has
// ended the session since the last read.
func (d *Drive) Tabs(ctx context.Context) ([]sheet.Tab, error) {
	for attempt := 0; ; attempt++ {
		sid, err := d.session(ctx)
		if err != nil {
			return nil, err
		}
		data, err := d.export(ctx, sid)
		if errors.Is(err, errSession) && attempt == 0 {
			d.forget(sid)
			continue
		}
		if err != nil {
			return nil, err
		}
		tabs, err := xlsx.Read(data)
		if err != nil {
			return nil, fmt.Errorf("source %q: Synology Drive's export did not read: %w", d.name, err)
		}
		return tabs, nil
	}
}

/*
export is the spreadsheet as .xlsx.

Two calls the first time — which file the link is, then its export — and the
export alone after: a link names the same file for as long as it exists. The
export is posted to a path ending in the file's name, as Drive's own page
does; the name is what the NAS writes in its download header, and nothing here
reads it.
*/
func (d *Drive) export(ctx context.Context, sid string) ([]byte, error) {
	fileID, file, err := d.lookup(ctx, sid)
	if err != nil {
		return nil, err
	}
	res, err := d.post(ctx, "/webapi/entry.cgi/"+url.PathEscape(file), url.Values{
		"api": {"SYNO.Office.Export"}, "version": {"1"}, "method": {"download"},
		"path": {"id:" + fileID}, "_sid": {sid},
	})
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body := &io.LimitedReader{R: res.Body, N: MaxResponse + 1}
	data, err := io.ReadAll(body)
	switch {
	case err != nil:
		return nil, fmt.Errorf("source %q: reading Synology Drive's export: %w", d.name, err)
	case len(data) > MaxResponse:
		return nil, fmt.Errorf("%w: source %q is over %d MiB", ErrTooLarge, d.name, MaxResponse>>20)
	case bytes.HasPrefix(data, []byte("PK")):
		return data, nil
	}
	// Not a workbook, so DSM's answer saying why.
	var ans answer
	if json.Unmarshal(data, &ans) == nil && !ans.Success {
		return nil, d.refused("exporting", ans.Error.Code)
	}
	return nil, fmt.Errorf("source %q: Synology Drive answered %d without a workbook — a "+
		"spreadsheet with a password cannot be exported", d.name, res.StatusCode)
}

// lookup is the file the link names, once per client.
func (d *Drive) lookup(ctx context.Context, sid string) (string, string, error) {
	d.mu.Lock()
	fileID, file := d.fileID, d.file
	d.mu.Unlock()
	if fileID != "" {
		return fileID, file, nil
	}
	var info struct {
		Name   string      `json:"name"`
		FileID json.Number `json:"file_id"`
	}
	if err := d.call(ctx, "finding", url.Values{
		"api": {"SYNO.SynologyDrive.Files"}, "version": {"3"}, "method": {"get"},
		"path": {"link:" + d.id}, "_sid": {sid},
	}, &info); err != nil {
		return "", "", err
	}
	if !strings.HasSuffix(strings.ToLower(info.Name), ".osheet") || info.FileID == "" {
		return "", "", fmt.Errorf("source %q: the link is to %q, which is not a Synology "+
			"Office spreadsheet", d.name, info.Name)
	}
	file = info.Name[:len(info.Name)-len(".osheet")] + ".xlsx"
	d.mu.Lock()
	d.fileID, d.file = info.FileID.String(), file
	d.mu.Unlock()
	return info.FileID.String(), file, nil
}

// answer is the envelope every DSM web API call answers in.
type answer struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   struct {
		Code int `json:"code"`
	} `json:"error"`
}

// call is one DSM web API call whose answer is JSON, its data decoded into v.
func (d *Drive) call(ctx context.Context, doing string, form url.Values, v any) error {
	res, err := d.post(ctx, "/webapi/entry.cgi", form)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var ans answer
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&ans); err != nil {
		return fmt.Errorf("source %q: DSM answered %d, and not in JSON — is dsm the "+
			"DiskStation's own address?", d.name, res.StatusCode)
	}
	if !ans.Success {
		return d.refused(doing, ans.Error.Code)
	}
	if v == nil {
		return nil
	}
	return json.Unmarshal(ans.Data, v)
}

func (d *Drive) post(ctx context.Context, path string, form url.Values) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.account.DSM+path,
		strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := d.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("source %q: reaching DSM: %w", d.name, err)
	}
	return res, nil
}

/*
refused says why DSM would not, in the words somebody acts on.

The codes are DSM's own, from its web API guide: the common ones any API can
answer, and the sign-in ones SYNO.API.Auth answers.
*/
func (d *Drive) refused(doing string, code int) error {
	switch code {
	case 106, 107, 119:
		return errSession
	case 102, 103, 104:
		return fmt.Errorf("source %q: this NAS has no Synology Drive export (DSM code %d) — "+
			"install Synology Drive Server and Synology Office, DSM 7", d.name, code)
	case 105:
		return fmt.Errorf("source %q: the DSM account %s cannot open this spreadsheet (DSM code %d) — "+
			"share it with that account, or move it to a shared folder it can read",
			d.name, d.account.Username, code)
	case 400, 401, 402, 408, 409, 410:
		return fmt.Errorf("source %q: DSM refused %s (code %d) — check the account is enabled "+
			"and the password is current", d.name, d.account.Username, code)
	case 403, 404, 406:
		return fmt.Errorf("source %q: DSM wants a two-factor code for %s (code %d) — use an "+
			"account without two-factor sign-in", d.name, d.account.Username, code)
	case 407:
		return fmt.Errorf("source %q: DSM has blocked this server's address (code 407) — "+
			"remove it from the NAS's auto block list", d.name)
	}
	return fmt.Errorf("source %q: DSM refused %s the spreadsheet (code %d)", d.name, doing, code)
}

// session is the DSM session id, signing in when there is none.
func (d *Drive) session(ctx context.Context) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sid != "" {
		return d.sid, nil
	}
	var got struct {
		SID string `json:"sid"`
	}
	if err := d.call(ctx, "signing in to", url.Values{
		"api": {"SYNO.API.Auth"}, "version": {"6"}, "method": {"login"},
		"account": {d.account.Username}, "passwd": {d.account.Password},
		// Synology Drive's session name: only a session under it may export.
		"session": {"SynologyDrive"}, "format": {"sid"},
	}, &got); err != nil {
		if errors.Is(err, errSession) {
			return "", fmt.Errorf("source %q: DSM would not sign %s in", d.name, d.account.Username)
		}
		return "", err
	}
	if got.SID == "" {
		return "", fmt.Errorf("source %q: DSM signed %s in without a session", d.name, d.account.Username)
	}
	d.sid = got.SID
	return d.sid, nil
}

// forget drops a session DSM ended, unless another read already replaced it.
func (d *Drive) forget(sid string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sid == sid {
		d.sid = ""
	}
}

// Close signs out, ending the DSM session.
func (d *Drive) Close() error {
	d.mu.Lock()
	sid := d.sid
	d.sid = ""
	d.mu.Unlock()
	if sid == "" {
		return nil
	}
	return d.call(context.Background(), "signing out of", url.Values{
		"api": {"SYNO.API.Auth"}, "version": {"6"}, "method": {"logout"},
		"session": {"SynologyDrive"}, "_sid": {sid},
	}, nil)
}
