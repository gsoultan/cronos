// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Secrets a worker is given: enrollment tokens, keys and ids.

package worker

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

/*
Two credentials, both shown once and stored only as a hash.

An enrollment token is what an administrator copies into an install command. It
is spent on first use and expires within the hour, because it travels through a
terminal, a chat message and a shell history. The key is what the worker
receives in exchange and keeps; it never passes through a person.

The prefixes are there so a leaked one is recognisable in a log or a secret
scanner for what it is, and so a key pasted where a token belongs is refused
rather than hashed and looked up.
*/
const (
	tokenPrefix = "cwe_"
	keyPrefix   = "cwk_"
)

// NewToken returns an enrollment token.
func NewToken() string { return tokenPrefix + random(24) }

// NewKey returns a worker key.
func NewKey() string { return keyPrefix + random(32) }

// NewID names a worker.
func NewID() string { return "wkr_" + hex.EncodeToString(raw(8)) }

// IsToken says whether s is shaped like an enrollment token.
func IsToken(s string) bool { return strings.HasPrefix(s, tokenPrefix) && len(s) > len(tokenPrefix) }

// IsKey says whether s is shaped like a worker key.
func IsKey(s string) bool { return strings.HasPrefix(s, keyPrefix) && len(s) > len(keyPrefix) }

// Hash is what is stored for a token or a key.
func Hash(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func random(n int) string { return base64.RawURLEncoding.EncodeToString(raw(n)) }

// raw panics rather than return a predictable secret. crypto/rand does not
// fail on any platform this builds for; if it ever did, an enrollment token
// of zeroes would be worse than a crash.
func raw(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("worker: no randomness: " + err.Error())
	}
	return b
}

// NewJobID names a relayed job.
func NewJobID() string { return "job_" + hex.EncodeToString(raw(12)) }
