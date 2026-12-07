// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Keyed checks a mirror's own signature, made with a key the deployment names.

package cosign

import (
	"crypto"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
)

/*
Keyed accepts SHA256SUMS signed with one named key, and nothing else.

For a deployment that cannot reach GitHub or Sigstore: somebody copies each
release into the internal network, checks it there with cosign verify-blob,
and signs SHA256SUMS again with the organisation's own key
(`cosign sign-blob --key cosign.key --bundle SHA256SUMS.cosign.bundle`). The
servers are given the public half. Setting it replaces the release workflow's
identity rather than adding to it, so a mirror's key is not a second way in.
*/
type Keyed struct {
	key crypto.PublicKey
}

// NewKeyed reads a PEM public key, as `cosign generate-key-pair` writes it.
func NewKeyed(pemKey []byte) (*Keyed, error) {
	block, _ := pem.Decode(pemKey)
	if block == nil {
		return nil, errors.New("cosign: CRONOS_UPDATE_KEY is not a PEM public key")
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("cosign: CRONOS_UPDATE_KEY: %w", err)
	}
	return &Keyed{key: key}, nil
}

// Verify checks the bundle's signature with the key. The tag is not part of
// what a key signs, and is ignored.
func (k *Keyed) Verify(sums, bundle []byte, _ string) error {
	var b bundleFile
	if err := json.Unmarshal(bundle, &b); err != nil {
		return fmt.Errorf("cosign: the signature file is not a cosign bundle: %w", err)
	}
	sig, err := base64.StdEncoding.DecodeString(b.Signature)
	if err != nil {
		return errors.New("cosign: the signature is not base64")
	}
	if err := signedBy(k.key, sums, sig); err != nil {
		return fmt.Errorf("cosign: SHA256SUMS is not signed by CRONOS_UPDATE_KEY: %w", err)
	}
	return nil
}
