// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Service account assertions, exchanged for an access token.

package google

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultTokenURI = "https://oauth2.googleapis.com/token"
	scope           = "https://www.googleapis.com/auth/spreadsheets.readonly"
	// early is how long before Google's expiry a token is replaced, so a read
	// that starts with a minute left does not end with none.
	early = time.Minute
)

// privateKey reads the PEM the console puts in a key's private_key field.
func privateKey(pemText string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemText))
	if block == nil {
		return nil, errors.New("google: the service account's private_key is not PEM")
	}
	if k, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if rk, ok := k.(*rsa.PrivateKey); ok {
			return rk, nil
		}
		return nil, errors.New("google: the service account's private_key is not RSA")
	}
	k, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("google: the service account's private_key does not parse")
	}
	return k, nil
}

/*
tokenURL is where the assertion is exchanged, as the key names it.

The key's own token_uri, because that is what Google's libraries honour and a
key for another Google endpoint carries another one. HTTPS only, except to this
machine, which is what a test stands in on: the assertion is a credential for
the next hour, and it is not sent in clear to anywhere that can be wiretapped.
*/
func tokenURL(fromKey string) (string, error) {
	if fromKey == "" {
		return defaultTokenURI, nil
	}
	u, err := url.Parse(fromKey)
	if err != nil {
		return "", errors.New("google: the service account's token_uri is not a URL")
	}
	if u.Scheme == "https" || (u.Scheme == "http" && loopback(u.Hostname())) {
		return fromKey, nil
	}
	return "", fmt.Errorf("google: the service account's token_uri must be https, not %s", u.Scheme)
}

func loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// assertion is the signed JWT a service account trades for an access token.
func assertion(email, keyID, aud string, key *rsa.PrivateKey, now time.Time) (string, error) {
	header := map[string]string{"alg": "RS256", "typ": "JWT"}
	if keyID != "" {
		header["kid"] = keyID
	}
	claims := map[string]any{
		"iss": email, "scope": scope, "aud": aud,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}
	h, _ := json.Marshal(header)
	c, _ := json.Marshal(claims)
	enc := base64.RawURLEncoding
	signing := enc.EncodeToString(h) + "." + enc.EncodeToString(c)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", fmt.Errorf("google: signing the assertion: %w", err)
	}
	return signing + "." + enc.EncodeToString(sig), nil
}

// exchange trades an assertion for an access token and its expiry.
func exchange(ctx context.Context, hc *http.Client, endpoint, jwt string) (string, time.Time, error) {
	form := url.Values{
		"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"assertion":  {jwt},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint,
		strings.NewReader(form.Encode()))
	if err != nil {
		return "", time.Time{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := hc.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("google: asking for a token: %w", err)
	}
	defer res.Body.Close()
	var body struct {
		Token       string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	_ = json.NewDecoder(limited(res.Body)).Decode(&body)
	if res.StatusCode != http.StatusOK || body.Token == "" {
		// Google's own words: invalid_grant with "Invalid JWT Signature" is a
		// deleted key, and nothing here could say it better.
		return "", time.Time{}, fmt.Errorf("google: the service account was refused a token "+
			"(%d %s: %s)", res.StatusCode, body.Error, body.Description)
	}
	return body.Token, time.Now().Add(time.Duration(body.ExpiresIn) * time.Second), nil
}
