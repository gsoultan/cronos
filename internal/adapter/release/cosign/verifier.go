// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Verifier checks a keyless cosign bundle against Sigstore's public roots.

package cosign

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"time"
)

//go:embed trusted_root.json
var trustedRoot []byte

// Who signs releases, and who vouches for them.
const (
	// Workflow is the identity a release certificate must name, before the
	// tag: the release workflow of this repository.
	Workflow = "https://github.com/gsoultan/cronos/.github/workflows/release.yml@refs/tags/"
	// Issuer is the OIDC issuer that identity comes from.
	Issuer = "https://token.actions.githubusercontent.com"
)

var (
	oidIssuerV1 = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 57264, 1, 1}
	oidIssuerV2 = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 57264, 1, 8}
)

// Verifier checks keyless bundles. Build it with Public.
type Verifier struct {
	roots, intermediates *x509.CertPool
	logs                 map[string]crypto.PublicKey
	identity             string
}

// Public is the verifier for releases of this repository, trusting Sigstore's
// public-good instance.
func Public() (*Verifier, error) { return trusting(trustedRoot, Workflow) }

// trusting reads a trusted_root.json. Split from Public so a test can trust
// something else.
func trusting(raw []byte, identity string) (*Verifier, error) {
	var tr rootFile
	if err := json.Unmarshal(raw, &tr); err != nil {
		return nil, fmt.Errorf("cosign: reading the trusted root: %w", err)
	}
	v := &Verifier{roots: x509.NewCertPool(), intermediates: x509.NewCertPool(),
		logs: map[string]crypto.PublicKey{}, identity: identity}
	for _, ca := range tr.CAs {
		for _, c := range ca.Chain.Certificates {
			cert, err := x509.ParseCertificate(c.Raw)
			if err != nil {
				return nil, fmt.Errorf("cosign: a Fulcio certificate: %w", err)
			}
			if bytes.Equal(cert.RawIssuer, cert.RawSubject) {
				v.roots.AddCert(cert)
			} else {
				v.intermediates.AddCert(cert)
			}
		}
	}
	for _, l := range tr.Logs {
		key, err := x509.ParsePKIXPublicKey(l.Key.Raw)
		if err != nil {
			return nil, fmt.Errorf("cosign: a Rekor key: %w", err)
		}
		v.logs[hex.EncodeToString(l.ID.KeyID)] = key
	}
	return v, nil
}

// Verify checks that bundle is the release workflow's signature at tag over
// sums. Nil means every check passed; anything else names the one that did
// not.
func (v *Verifier) Verify(sums, bundle []byte, tag string) error {
	var b bundleFile
	if err := json.Unmarshal(bundle, &b); err != nil {
		return fmt.Errorf("cosign: the signature file is not a cosign bundle: %w", err)
	}
	cert, err := b.certificate()
	if err != nil {
		return err
	}
	at := time.Unix(b.Rekor.Payload.IntegratedTime, 0)
	if err := v.chain(cert, at); err != nil {
		return err
	}
	if err := v.names(cert, tag); err != nil {
		return err
	}
	sig, err := base64.StdEncoding.DecodeString(b.Signature)
	if err != nil {
		return errors.New("cosign: the signature is not base64")
	}
	if err := signedBy(cert.PublicKey, sums, sig); err != nil {
		return fmt.Errorf("cosign: the signature does not match SHA256SUMS: %w", err)
	}
	return v.logged(b, sums, cert)
}

// chain checks the certificate against Fulcio, at the time it was used.
func (v *Verifier) chain(cert *x509.Certificate, at time.Time) error {
	_, err := cert.Verify(x509.VerifyOptions{
		Roots: v.roots, Intermediates: v.intermediates, CurrentTime: at,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning},
	})
	if err != nil {
		return fmt.Errorf("cosign: the certificate is not from Sigstore's Fulcio: %w", err)
	}
	return nil
}

// names checks the certificate is the release workflow's, at this tag.
func (v *Verifier) names(cert *x509.Certificate, tag string) error {
	want := v.identity + tag
	found := false
	for _, u := range cert.URIs {
		found = found || u.String() == want
	}
	if !found {
		return fmt.Errorf("cosign: signed by %s, not by %s", uris(cert), want)
	}
	if issuer := issuerOf(cert); issuer != Issuer {
		return fmt.Errorf("cosign: the identity was issued by %q, not GitHub Actions", issuer)
	}
	return nil
}

// logged checks Rekor's promise and that it is a promise about this.
func (v *Verifier) logged(b bundleFile, sums []byte, cert *x509.Certificate) error {
	p := b.Rekor.Payload
	key, ok := v.logs[p.LogID]
	if !ok {
		return fmt.Errorf("cosign: recorded in a transparency log this build does not know (%s)", p.LogID)
	}
	canon, _ := json.Marshal(struct {
		Body           string `json:"body"`
		IntegratedTime int64  `json:"integratedTime"`
		LogID          string `json:"logID"`
		LogIndex       int64  `json:"logIndex"`
	}{p.Body, p.IntegratedTime, p.LogID, p.LogIndex})
	set, err := base64.StdEncoding.DecodeString(b.Rekor.SET)
	if err != nil || signedBy(key, canon, set) != nil {
		return errors.New("cosign: the transparency log's timestamp does not verify")
	}
	return entryMatches(p.Body, sums, b.Signature, cert)
}

// signedBy checks sig over the SHA-256 of msg (ECDSA), or msg itself (Ed25519).
func signedBy(key crypto.PublicKey, msg, sig []byte) error {
	switch k := key.(type) {
	case *ecdsa.PublicKey:
		h := sha256.Sum256(msg)
		if !ecdsa.VerifyASN1(k, h[:], sig) {
			return errors.New("ECDSA signature does not verify")
		}
	case ed25519.PublicKey:
		if !ed25519.Verify(k, msg, sig) {
			return errors.New("Ed25519 signature does not verify")
		}
	default:
		return fmt.Errorf("unsupported key %T", key)
	}
	return nil
}

func issuerOf(cert *x509.Certificate) string {
	for _, e := range cert.Extensions {
		switch {
		case e.Id.Equal(oidIssuerV2):
			var s string
			if _, err := asn1.Unmarshal(e.Value, &s); err == nil {
				return s
			}
		case e.Id.Equal(oidIssuerV1):
			return string(e.Value)
		}
	}
	return ""
}

func uris(cert *x509.Certificate) string {
	if len(cert.URIs) == 0 {
		return "nobody named"
	}
	return cert.URIs[0].String()
}

// pemCertificate reads a certificate that may be base64 of PEM, as cosign
// writes it, or PEM.
func pemCertificate(raw []byte) (*x509.Certificate, error) {
	if dec, err := base64.StdEncoding.DecodeString(string(raw)); err == nil {
		raw = dec
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("cosign: the bundle's certificate is not PEM")
	}
	return x509.ParseCertificate(block.Bytes)
}
