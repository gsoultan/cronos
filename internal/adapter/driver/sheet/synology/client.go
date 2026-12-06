// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Client reads one Synology Office spreadsheet as one DSM account.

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
	"strconv"
	"sync"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
	"github.com/gsoultan/cronos/internal/core/definition"
)

// MaxResponse is the most one answer may weigh, as for Google: a sheet past it
// is a table that wants to be in a database.
const MaxResponse = 64 << 20

// ErrTooLarge is a sheet whose cells weigh more than MaxResponse.
var ErrTooLarge = errors.New("synology: the spreadsheet is larger than cronos reads")

// errExpired is a token the API no longer honours, which is worth one sign-in.
var errExpired = errors.New("synology: token expired")

/*
Client reads one spreadsheet as one DSM account.

One per source, holding that account's token and nobody else's. Close signs
it out, which ends the DSM session the token is tied to — a NAS keeps a list
of them, and a reporting tool that leaves one behind per refresh fills it.
*/
type Client struct {
	name, id string
	account  definition.SynologyAccount
	http     *http.Client

	mu    sync.Mutex
	token string
}

// New is a client for the source's spreadsheet, or why there cannot be one.
// hc may be nil, for one bounded by the source's statement timeout.
func New(src definition.DataSource, hc *http.Client) (*Client, error) {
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
	return &Client{name: src.Name, id: id, account: account, http: hc}, nil
}

// Tabs reads every tab of the spreadsheet, cells typed by their format.
func (c *Client) Tabs(ctx context.Context) ([]sheet.Tab, error) {
	var doc spreadsheet
	if err := c.get(ctx, "/spreadsheets/"+url.PathEscape(c.id), &doc); err != nil {
		return nil, err
	}
	tabs := make([]sheet.Tab, 0, len(doc.Sheets))
	for _, sh := range doc.Sheets {
		tab := sheet.Tab{Title: sh.Properties.Title}
		if sh.RowCount > 0 && sh.ColCount > 0 {
			// Whole rows, one to the last: the API clamps the columns to the
			// sheet's width, and splits the name from the range at the last
			// '!', so a tab called "Q1 Sales" needs no quoting.
			rng := sh.Properties.Title + "!1:" + strconv.Itoa(sh.RowCount)
			var st styles
			if err := c.get(ctx, "/spreadsheets/"+url.PathEscape(c.id)+"/styles/"+
				url.PathEscape(rng), &st); err != nil {
				return nil, fmt.Errorf("tab %q: %w", tab.Title, err)
			}
			tab.Rows = st.rows()
		}
		tabs = append(tabs, tab)
	}
	return tabs, nil
}

// get reads one answer, signing in first if needed and once more if the
// token turns out to have died with its DSM session.
func (c *Client) get(ctx context.Context, path string, into any) error {
	for attempt := 0; ; attempt++ {
		token, err := c.bearer(ctx)
		if err != nil {
			return err
		}
		err = c.read(ctx, path, token, into)
		if !errors.Is(err, errExpired) || attempt > 0 {
			return err
		}
		c.forget(token)
	}
}

func (c *Client) read(ctx context.Context, path, token string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.account.API+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("source %q: reaching the Spreadsheet API: %w", c.name, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return c.refused(res)
	}
	body := &io.LimitedReader{R: res.Body, N: MaxResponse}
	if err := json.NewDecoder(body).Decode(into); err != nil {
		if body.N <= 0 {
			return fmt.Errorf("%w: source %q is over %d MiB", ErrTooLarge, c.name, MaxResponse>>20)
		}
		return fmt.Errorf("source %q: the Spreadsheet API's answer did not parse: %w", c.name, err)
	}
	return nil
}

// refused says why the API would not answer, in the words somebody acts on.
func (c *Client) refused(res *http.Response) error {
	var body struct {
		Message string `json:"message"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body)
	switch res.StatusCode {
	case http.StatusUnauthorized:
		return errExpired
	case http.StatusForbidden:
		return fmt.Errorf("source %q: the DSM account %s cannot open this spreadsheet — share "+
			"it with that account, or move it to a shared folder it can read", c.name, c.account.Username)
	case http.StatusNotFound:
		return fmt.Errorf("source %q: no spreadsheet has the id %s", c.name, c.id)
	}
	return fmt.Errorf("source %q: the Spreadsheet API answered %d: %s", c.name, res.StatusCode, body.Message)
}

// bearer is the token, signing in when there is none.
func (c *Client) bearer(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" {
		return c.token, nil
	}
	tok, err := c.authorize(ctx)
	if err != nil {
		return "", err
	}
	c.token = tok
	return tok, nil
}

// forget drops a token the API refused, unless another read already replaced it.
func (c *Client) forget(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token == token {
		c.token = ""
	}
}

/*
authorize signs in to DSM through the API, and returns its token.

The DSM address goes with the password, as the API asks: the container signs
in to whichever DiskStation it is told, which is why that address is sealed
in the same secret as the password and not left in the editable definition.
*/
func (c *Client) authorize(ctx context.Context) (string, error) {
	b, _ := json.Marshal(map[string]string{
		"username": c.account.Username, "password": c.account.Password,
		"host": c.account.Host, "protocol": c.account.Protocol,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.account.API+"/spreadsheets/authorize", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("source %q: reaching the Spreadsheet API: %w", c.name, err)
	}
	defer res.Body.Close()
	var body struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body)
	if res.StatusCode != http.StatusOK || body.Token == "" {
		// The usual causes, since the API says only Unauthorized: a wrong
		// password, an account with two-factor sign-in (the API has no field
		// for a code), or a DSM address whose certificate does not match.
		return "", fmt.Errorf("source %q: DSM refused %s (%d) — check the password, that the "+
			"account has no two-factor sign-in, and that dsm is the name on the NAS's "+
			"certificate", c.name, c.account.Username, res.StatusCode)
	}
	return body.Token, nil
}

// Close signs out, ending the DSM session the token holds open.
func (c *Client) Close() error {
	c.mu.Lock()
	token := c.token
	c.token = ""
	c.mu.Unlock()
	if token == "" {
		return nil
	}
	req, err := http.NewRequest(http.MethodPost, c.account.API+"/spreadsheets/authorize/token/revoke", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	return res.Body.Close()
}
