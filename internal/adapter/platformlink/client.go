// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Client is a worker's side of the connection to its platform: enroll, check
// in, and fetch an organization's snapshot.

package platformlink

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
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

/*
Every call is the worker dialling the platform. Nothing here listens.

The platform's address is HTTPS in production; plain HTTP is accepted for a
platform on localhost, which is the development path and the test path, and
refused anywhere else, because the snapshot carries secrets in the clear inside
it and TLS is the only thing protecting them on the wire.
*/

// ErrUnauthorised is the platform refusing the key or the token. A worker that
// gets it has been removed, or was never enrolled.
var ErrUnauthorised = errors.New("platformlink: the platform refused this worker")

// Client talks to one platform.
type Client struct {
	base    string
	key     string
	version string
	http    *http.Client
}

// New returns a client for the platform at base, speaking as the build named
// version.
func New(base, version string) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("platformlink: %q is not a platform address", base)
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && local(u.Hostname())) {
		return nil, fmt.Errorf("platformlink: %s must be https: the snapshot carries secrets", base)
	}
	return &Client{base: u.String(), version: version,
		http: &http.Client{Timeout: 60 * time.Second}}, nil
}

func local(host string) bool { return host == "localhost" || host == "127.0.0.1" || host == "::1" }

// WithKey is the client speaking as an enrolled worker.
func (c *Client) WithKey(key string) *Client { d := *c; d.key = key; return &d }

// Enroll trades a token for the worker's key.
func (c *Client) Enroll(ctx context.Context, token string) (worker.Worker, string, error) {
	var out struct {
		Worker worker.Worker `json:"worker"`
		Key    string        `json:"key"`
	}
	body, _ := json.Marshal(map[string]string{"token": token})
	if _, err := c.do(ctx, http.MethodPost, "/v1/worker/enroll", body, nil, &out); err != nil {
		return worker.Worker{}, "", err
	}
	return out.Worker, out.Key, nil
}

// Hello checks in and returns what the platform says this worker serves.
//
// release is the release the platform wants its workers on, or "" while it
// has none to give: a platform that is not a release, or one mid-update.
func (c *Client) Hello(ctx context.Context) (me worker.Worker, release string, err error) {
	var out struct {
		Worker  worker.Worker `json:"worker"`
		Release string        `json:"release"`
	}
	_, err = c.do(ctx, http.MethodPost, "/v1/worker/hello", nil, nil, &out)
	return out.Worker, out.Release, err
}

// releaseLimit bounds a release file: an archive is about 30 MB.
const releaseLimit = 512 << 20

// ReleaseFile downloads one file of that release through the platform.
func (c *Client) ReleaseFile(ctx context.Context, name string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/v1/worker/release/"+url.PathEscape(name), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cronos-Worker-Version", c.version)
	req.Header.Set("Authorization", "Bearer "+c.key)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, c.read(resp, &struct{}{})
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, releaseLimit+1))
	if err == nil && len(b) > releaseLimit {
		err = fmt.Errorf("platformlink: %s is implausibly large", name)
	}
	return b, err
}

// Snapshot fetches one organization. changed is false, and the snapshot
// empty, when the platform says the worker already holds digest.
func (c *Client) Snapshot(ctx context.Context, org, digest string) (worker.Snapshot, bool, error) {
	var out worker.Snapshot
	hdr := map[string]string{"Cronos-Worker-Protocol": strconv.Itoa(worker.Protocol)}
	if digest != "" {
		hdr["If-None-Match"] = `"` + digest + `"`
	}
	code, err := c.do(ctx, http.MethodGet, "/v1/worker/snapshot?org="+url.QueryEscape(org), nil, hdr, &out)
	if err != nil || code == http.StatusNotModified {
		return worker.Snapshot{}, false, err
	}
	return out, true, nil
}

// Jobs waits for the queries the platform has for this worker: the long poll
// returns within half a minute, with none if there were none.
func (c *Client) Jobs(ctx context.Context) ([]worker.Job, error) {
	var out struct {
		Jobs []worker.Job `json:"jobs"`
	}
	_, err := c.do(ctx, http.MethodGet, "/v1/worker/jobs", nil, nil, &out)
	return out.Jobs, err
}

// Finish sends a job's answer.
func (c *Client) Finish(ctx context.Context, id string, answer worker.Answer) error {
	body, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	_, err = c.do(ctx, http.MethodPost, "/v1/worker/jobs/"+url.PathEscape(id), body, nil, nil)
	return err
}

func (c *Client) do(ctx context.Context, method, path string, body []byte,
	hdr map[string]string, into any) (int, error) {

	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cronos-Worker-Version", c.version)
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, c.read(resp, into)
}

func (c *Client) read(resp *http.Response, into any) error {
	switch {
	case resp.StatusCode == http.StatusNotModified, into == nil:
		return nil
	case resp.StatusCode == http.StatusUnauthorized:
		return ErrUnauthorised
	case resp.StatusCode >= 300:
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return fmt.Errorf("platformlink: the platform answered %d: %s", resp.StatusCode, bytes.TrimSpace(msg))
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 256<<20)).Decode(into)
}
