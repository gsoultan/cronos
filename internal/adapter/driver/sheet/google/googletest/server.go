// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A stand-in for Google token and Sheets endpoints.

/*
Package googletest is a stand-in for Google's token endpoint and Sheets API.

It checks what Google checks — that the assertion is signed by the key it
handed out, asks for the read-only scope, and that the bearer is the token it
minted — so a test that passes against it has sent what Google would accept.
*/
package googletest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
)

// Server is the stand-in. Sheets maps a spreadsheet id to the JSON body its
// read answers with; Shared lists which ids the account may read.
type Server struct {
	*httptest.Server
	Email string
	// Key is the service account key JSON a source is given.
	Key string
	// Reads counts spreadsheet reads, so a test can see the cache work.
	Reads atomic.Int64

	mu     sync.Mutex
	pub    *rsa.PublicKey
	token  string
	sheets map[string]string
}

// New starts a stand-in holding no spreadsheets.
func New() *Server {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	s := &Server{Email: "reader@cronos-test.iam.gserviceaccount.com", pub: &key.PublicKey,
		token: "ya29.test-token", sheets: map[string]string{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	k, _ := json.Marshal(map[string]string{
		"type": "service_account", "client_email": s.Email, "private_key_id": "k1",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		"token_uri":   s.URL + "/token",
	})
	s.Key = string(k)
	return s
}

// Put makes a spreadsheet readable, answering with body.
func (s *Server) Put(id, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sheets[id] = body
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/token" {
		s.mint(w, r)
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+s.token {
		http.Error(w, `{"error":{"message":"bad token"}}`, http.StatusUnauthorized)
		return
	}
	id, ok := strings.CutPrefix(r.URL.Path, "/v4/spreadsheets/")
	s.mu.Lock()
	body, found := s.sheets[id]
	s.mu.Unlock()
	if !ok || !found {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"message":"The caller does not have permission"}}`))
		return
	}
	s.Reads.Add(1)
	_, _ = w.Write([]byte(body))
}

// mint checks the assertion's signature and scope, and answers with a token.
func (s *Server) mint(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	parts := strings.Split(r.PostForm.Get("assertion"), ".")
	if len(parts) != 3 {
		http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
		return
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(s.pub, crypto.SHA256, sum[:], sig) != nil {
		http.Error(w, `{"error":"invalid_grant","error_description":"Invalid JWT Signature."}`,
			http.StatusBadRequest)
		return
	}
	claims, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var c struct{ Iss, Scope string }
	_ = json.Unmarshal(claims, &c)
	if c.Iss != s.Email || !strings.HasSuffix(c.Scope, "spreadsheets.readonly") {
		http.Error(w, `{"error":"invalid_scope"}`, http.StatusBadRequest)
		return
	}
	_, _ = w.Write([]byte(`{"access_token":"` + s.token + `","expires_in":3600,"token_type":"Bearer"}`))
}
