// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Feed reads releases from GitHub's API, or from a mirror serving its shape.

/*
Package feed lists cronos releases and downloads their files.

The default is GitHub's releases API for gsoultan/cronos. A deployment that
cannot reach GitHub sets CRONOS_UPDATE_FEED to a URL on its own network that
answers the same JSON — a static file is enough — with each asset's
browser_download_url pointing wherever the files were copied. What is trusted
is the signature, never the feed: a mirror that changes an archive fails its
checksum, and one that changes the checksums fails the signature.
*/
package feed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/gsoultan/cronos/internal/core/release"
)

// GitHub is the default feed.
const GitHub = "https://api.github.com/repos/gsoultan/cronos/releases?per_page=30"

// listLimit bounds the release list: thirty releases' notes, generously.
const listLimit = 4 << 20

// Feed reads one URL.
type Feed struct {
	url    string
	client *http.Client
}

// New reads releases from url; empty means GitHub.
func New(url string) *Feed {
	if url == "" {
		url = GitHub
	}
	return &Feed{url: url, client: &http.Client{Timeout: 10 * time.Minute}}
}

// entry is one release as GitHub's API lists it.
type entry struct {
	Tag       string    `json:"tag_name"`
	Draft     bool      `json:"draft"`
	Published time.Time `json:"published_at"`
	Body      string    `json:"body"`
	Page      string    `json:"html_url"`
	Assets    []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// Releases lists the published releases whose tag is a version, as the feed
// orders them.
func (f *Feed) Releases(ctx context.Context) ([]release.Release, error) {
	raw, err := f.Fetch(ctx, f.url, listLimit)
	if err != nil {
		return nil, err
	}
	var entries []entry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("the feed did not answer a list of releases: %w", err)
	}
	out := make([]release.Release, 0, len(entries))
	for _, e := range entries {
		v, err := release.Parse(e.Tag)
		if err != nil || e.Draft {
			continue
		}
		r := release.Release{Version: v, Published: e.Published, Notes: e.Body,
			Page: e.Page, Assets: map[string]string{}}
		for _, a := range e.Assets {
			if u := f.resolve(a.URL); u != "" {
				r.Assets[a.Name] = u
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// resolve reads an asset URL relative to the feed, so a mirror's static file
// can say "cronos_2.2.0_linux_amd64.tar.gz" rather than a full address.
func (f *Feed) resolve(ref string) string {
	base, err := url.Parse(f.url)
	if err != nil {
		return ""
	}
	u, err := base.Parse(ref)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	return u.String()
}

// Fetch downloads one file, refusing more than limit bytes.
func (f *Feed) Fetch(ctx context.Context, from string, limit int64) ([]byte, error) {
	if from == "" {
		return nil, errors.New("no address")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, from, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json, application/octet-stream")
	req.Header.Set("User-Agent", "cronos-updater")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close() //nolint:errcheck // read to the end or abandoned
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s", req.URL.Host, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("%s is larger than %d bytes", req.URL.Path, limit)
	}
	return body, nil
}
