// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests against the real signature on the v2.0.0 release, and forgeries of it.

package cosign

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"strings"
	"testing"
)

func fixture(t *testing.T) (sums, bundle []byte) {
	t.Helper()
	sums, err := os.ReadFile("testdata/v2.0.0.SHA256SUMS")
	if err != nil {
		t.Fatal(err)
	}
	bundle, err = os.ReadFile("testdata/v2.0.0.SHA256SUMS.cosign.bundle")
	if err != nil {
		t.Fatal(err)
	}
	return sums, bundle
}

// The signature the release workflow actually made for v2.0.0, downloaded from
// the release. If this fails, either the trusted root went stale or the
// checks are wrong — and every deployment would refuse every update.
func TestTheRealV2ReleaseVerifies(t *testing.T) {
	v, err := Public()
	if err != nil {
		t.Fatal(err)
	}
	sums, bundle := fixture(t)
	if err := v.Verify(sums, bundle, "v2.0.0"); err != nil {
		t.Fatalf("the published v2.0.0 signature was refused: %v", err)
	}
}

func TestOneChangedByteInTheChecksumsIsRefused(t *testing.T) {
	v, _ := Public()
	sums, bundle := fixture(t)
	forged := bytes.Replace(sums, []byte("9287e13a"), []byte("0287e13a"), 1)
	if err := v.Verify(forged, bundle, "v2.0.0"); err == nil {
		t.Fatal("a checksum file with a changed archive hash verified")
	}
}

// A genuine signature for one release presented as another: the downgrade or
// substitution a compromised mirror would try.
func TestASignatureForAnotherTagIsRefused(t *testing.T) {
	v, _ := Public()
	sums, bundle := fixture(t)
	err := v.Verify(sums, bundle, "v2.9.0")
	if err == nil || !strings.Contains(err.Error(), "not by") {
		t.Fatalf("v2.0.0's signature verified as v2.9.0: %v", err)
	}
}

// Somebody else's workflow can get a Fulcio certificate too. Only ours counts.
func TestAnotherRepositorysWorkflowIsRefused(t *testing.T) {
	v, _ := trusting(trustedRoot, "https://github.com/someone/else/.github/workflows/release.yml@refs/tags/")
	sums, bundle := fixture(t)
	if err := v.Verify(sums, bundle, "v2.0.0"); err == nil {
		t.Fatal("a certificate for gsoultan/cronos verified as another repository's")
	}
}

// A real signature with a self-signed certificate pasted in: what anybody
// with a key could produce. It must fail at the chain, before anything else.
func TestACertificateNotFromFulcioIsRefused(t *testing.T) {
	v, _ := Public()
	sums, bundle := fixture(t)
	var b map[string]any
	_ = json.Unmarshal(bundle, &b)
	b["cert"] = base64.StdEncoding.EncodeToString(selfSigned(t))
	forged, _ := json.Marshal(b)
	err := v.Verify(sums, forged, "v2.0.0")
	if err == nil || !strings.Contains(err.Error(), "Fulcio") {
		t.Fatalf("a self-signed certificate was accepted: %v", err)
	}
}

func TestAMirrorsKeyVerifiesItsOwnSignatureAndNothingElse(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	k, err := NewKeyed(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	if err != nil {
		t.Fatal(err)
	}
	sums, real := fixture(t)
	h := sha256.Sum256(sums)
	sig, _ := ecdsa.SignASN1(rand.Reader, key, h[:])
	own, _ := json.Marshal(map[string]string{"base64Signature": base64.StdEncoding.EncodeToString(sig)})
	if err := k.Verify(sums, own, ""); err != nil {
		t.Fatalf("the mirror's own signature was refused: %v", err)
	}
	if k.Verify(sums, real, "v2.0.0") == nil {
		t.Fatal("with a mirror key set, the workflow's signature was accepted too")
	}
}

func selfSigned(t *testing.T) []byte {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}
