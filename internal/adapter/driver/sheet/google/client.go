// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Client reads one spreadsheet as one service account.

package google

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/sheet"
	"github.com/gsoultan/cronos/internal/core/definition"
)

// MaxResponse is the most a spreadsheet's cells may weigh on the wire.
//
// Google allows ten million cells in a spreadsheet, and the whole grid is
// read into memory. 64 MiB is about a million cells: well past anything a
// person maintains by hand, and a spreadsheet past it is a table that wants
// to be in a database.
const MaxResponse = 64 << 20

// ErrTooLarge is a spreadsheet whose cells weigh more than MaxResponse.
var ErrTooLarge = errors.New("google: the spreadsheet is larger than cronos reads")

/*
Client reads one spreadsheet as one service account.

One per source, so the access token it holds is that account's and nobody
else's: a token cached in a map shared between sources is a map a key could be
looked up in by the wrong one.
*/
type Client struct {
	name, id string
	account  definition.ServiceAccount
	key      *rsa.PrivateKey
	tokenURL string
	api      string
	http     *http.Client

	mu      sync.Mutex
	token   string
	expires time.Time
}

// New is a client for the source's spreadsheet, or why there cannot be one.
func New(src definition.DataSource, opt Options) (*Client, error) {
	id, err := src.SpreadsheetID()
	if err != nil {
		return nil, err
	}
	account, err := definition.ParseServiceAccount(src.Credentials)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", src.Name, err)
	}
	key, err := privateKey(account.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", src.Name, err)
	}
	tu, err := tokenURL(account.TokenURI)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", src.Name, err)
	}
	hc := opt.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: src.Limits.Timeout()}
	}
	api := strings.TrimSuffix(opt.API, "/")
	if api == "" {
		api = DefaultAPI
	}
	return &Client{name: src.Name, id: id, account: account, key: key,
		tokenURL: tu, api: api, http: hc}, nil
}

// Account is the address the spreadsheet has to be shared with.
func (c *Client) Account() string { return c.account.Email }

// Tabs reads every grid tab of the spreadsheet, cells typed by their format.
func (c *Client) Tabs(ctx context.Context) ([]sheet.Tab, error) {
	token, err := c.bearer(ctx)
	if err != nil {
		return nil, err
	}
	q := url.Values{
		"includeGridData": {"true"},
		"fields": {"sheets(properties(title,sheetType)," +
			"data(rowData(values(effectiveValue,effectiveFormat/numberFormat/type))))"},
	}
	endpoint := c.api + "/v4/spreadsheets/" + url.PathEscape(c.id) + "?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("source %q: reading the spreadsheet: %w", c.name, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, c.refused(res)
	}
	var doc spreadsheet
	body := limited(res.Body)
	if err := json.NewDecoder(body).Decode(&doc); err != nil {
		if body.N <= 0 {
			return nil, fmt.Errorf("%w: source %q is over %d MiB", ErrTooLarge, c.name, MaxResponse>>20)
		}
		return nil, fmt.Errorf("source %q: Google's answer did not parse: %w", c.name, err)
	}
	return doc.tabs(), nil
}

// bearer is a live access token, minted when the last one is near its end.
func (c *Client) bearer(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Until(c.expires) > early {
		return c.token, nil
	}
	jwt, err := assertion(c.account.Email, c.account.KeyID, c.tokenURL, c.key, time.Now())
	if err != nil {
		return "", err
	}
	tok, exp, err := exchange(ctx, c.http, c.tokenURL, jwt)
	if err != nil {
		return "", fmt.Errorf("source %q: %w", c.name, err)
	}
	c.token, c.expires = tok, exp
	return tok, nil
}

/*
refused says why Google would not answer, in the words somebody acts on.

A 403 is almost always a spreadsheet nobody shared with the account, and the
fix is to share it with an address — so the address is in the sentence.
*/
func (c *Client) refused(res *http.Response) error {
	var body struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.NewDecoder(limited(res.Body)).Decode(&body)
	switch res.StatusCode {
	case http.StatusForbidden:
		return fmt.Errorf("source %q: %s cannot read this spreadsheet — share it with that "+
			"address, as a viewer (%s)", c.name, c.account.Email, body.Error.Message)
	case http.StatusNotFound:
		return fmt.Errorf("source %q: no spreadsheet has the id %s", c.name, c.id)
	case http.StatusTooManyRequests:
		return fmt.Errorf("source %q: Google's Sheets quota is spent for now — raise the "+
			"source's refresh interval (%s)", c.name, body.Error.Message)
	}
	return fmt.Errorf("source %q: Google answered %d: %s", c.name, res.StatusCode, body.Error.Message)
}

func limited(r io.Reader) *io.LimitedReader { return &io.LimitedReader{R: r, N: MaxResponse} }
