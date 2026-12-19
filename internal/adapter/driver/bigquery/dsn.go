// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// config is a BigQuery DSN, read.

package bigquery

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// config is what a DSN says.
type config struct {
	project, dataset, location string
	maxBytes                   int64
	// key is a service account's JSON key; nil means the process's own
	// Application Default Credentials.
	key []byte
}

var errDSN = errors.New("bigquery: the dsn is bigquery://project/dataset?location=…&maximumBytesBilled=…&credentials=…")

// parse reads a DSN. Its errors never repeat the DSN, which can hold a key.
func parse(dsn string) (config, error) {
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme != "bigquery" || u.Host == "" {
		return config{}, errDSN
	}
	c := config{project: u.Host, dataset: strings.Trim(u.Path, "/")}
	if c.dataset == "" || strings.Contains(c.dataset, "/") {
		return config{}, errDSN
	}
	// Not u.Query, which drops what it cannot decode: a key that did not
	// decode would quietly become the process's own credentials.
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return config{}, errDSN
	}
	for k := range q {
		if k != "location" && k != "maximumBytesBilled" && k != "credentials" {
			return config{}, errors.New("bigquery: the dsn takes only location, maximumBytesBilled and credentials")
		}
	}
	c.location = q.Get("location")
	if v := q.Get("maximumBytesBilled"); v != "" {
		if c.maxBytes, err = strconv.ParseInt(v, 10, 64); err != nil || c.maxBytes <= 0 {
			return config{}, errors.New("bigquery: maximumBytesBilled is a whole number of bytes")
		}
	}
	if v := q.Get("credentials"); v != "" {
		if c.key, err = serviceAccount(v); err != nil {
			return config{}, err
		}
	}
	return c, nil
}

/*
serviceAccount decodes a key and accepts only a service account's.

Only that type, because the others are instructions: an external account key
names a URL or a file the client fetches its token from, and a DSN is written
by whoever may publish a datasource, who should not be able to make the server
read a file or call an address of their choosing.
*/
func serviceAccount(v string) ([]byte, error) {
	// A + pasted into the query unencoded arrives as a space, and base64 has
	// no spaces of its own to confuse it with.
	v = strings.ReplaceAll(v, " ", "+")
	key, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		if key, err = base64.URLEncoding.DecodeString(v); err != nil {
			return nil, errors.New("bigquery: credentials is a service account key, base64-encoded")
		}
	}
	var head struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(key, &head) != nil || head.Type != "service_account" {
		return nil, errors.New("bigquery: credentials must be a service account key")
	}
	return key, nil
}
