// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Command cronos-token mints an embed token.

// Command cronos-token mints an embed token.
//
// What a host application's backend does server-to-server before rendering a
// report. It exists as a command because the alternative during development is
// pasting a token from a log, and a token you cannot mint on demand is one
// people extend the lifetime of instead.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/platform/token"
)

func main() {
	var (
		org      = flag.String("org", tenant("CRONOS_ORG"), "organization id")
		project  = flag.String("project", tenant("CRONOS_PROJECT"), "project id")
		subject  = flag.String("subject", "demo-user", "who this is, in the host's own model")
		report   = flag.String("report", "", "pin the token to one report")
		audience = flag.String("audience", token.Embed, "embed (an end customer) or portal (an author)")
		role     = flag.String("role", "editor", "project role, for a portal token")
		scope    = flag.String("scope", "", "row scope, as key=value,key=value")
		params   = flag.String("params", "", "pinned dataset params, as key=value,key=value")
		lifetime = flag.Duration("for", time.Hour, "how long it lives")
	)
	flag.Parse()

	key, name := signingKey(*audience)
	if key == "" {
		fmt.Fprintln(os.Stderr, name+" is required")
		os.Exit(1)
	}
	signer, err := token.NewSigner([]byte(key))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	tok, err := signer.Mint(token.Claims{
		Audience: *audience, Role: *role,
		Org: *org, Project: *project, Subject: *subject, Report: *report,
		Scope: pairs(*scope), Params: anyPairs(*params),
	}, *lifetime)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if flag.Arg(0) == "-v" {
		claims, _ := signer.Verify(tok, *audience)
		b, _ := json.MarshalIndent(claims, "", "  ")
		fmt.Fprintln(os.Stderr, string(b))
	}
	fmt.Println(tok)
}

// signingKey picks the key the server verifies this audience with, and names
// the variable it came from. An embed token is signed with CRONOS_EMBED_KEY
// where a deployment has one — the key a host application holds — and with the
// signing key where it does not, which is what the server accepts in each case.
func signingKey(audience string) (key, name string) {
	if audience == token.Embed {
		if k := os.Getenv("CRONOS_EMBED_KEY"); k != "" {
			return k, "CRONOS_EMBED_KEY"
		}
		return os.Getenv("CRONOS_SIGNING_KEY"), "CRONOS_EMBED_KEY or CRONOS_SIGNING_KEY"
	}
	return os.Getenv("CRONOS_SIGNING_KEY"), "CRONOS_SIGNING_KEY"
}

// tenant is the organisation or project cronosd serves when it is started with
// the same environment, so a token minted with no -org or -project opens the
// server beside it. It defaulted to acme/finance against a server defaulting to
// default/default, and the README's first token was refused as "No such report".
func tenant(key string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return "default"
}

func pairs(s string) map[string]string {
	if s == "" {
		return nil
	}
	out := map[string]string{}
	for _, kv := range strings.Split(s, ",") {
		if k, v, ok := strings.Cut(kv, "="); ok {
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out
}

func anyPairs(s string) map[string]any {
	out := map[string]any{}
	for k, v := range pairs(s) {
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
