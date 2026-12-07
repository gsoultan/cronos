// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The JSON shapes cosign and Sigstore write, and the Rekor entry check.

package cosign

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
)

// bundleFile is what `cosign sign-blob --bundle` writes.
type bundleFile struct {
	Signature string `json:"base64Signature"`
	Cert      string `json:"cert"`
	Rekor     struct {
		SET     string `json:"SignedEntryTimestamp"`
		Payload struct {
			Body           string `json:"body"`
			IntegratedTime int64  `json:"integratedTime"`
			LogIndex       int64  `json:"logIndex"`
			LogID          string `json:"logID"`
		} `json:"Payload"`
	} `json:"rekorBundle"`
}

func (b bundleFile) certificate() (*x509.Certificate, error) {
	if b.Cert == "" {
		return nil, errors.New("cosign: the bundle carries no certificate, so it was not signed by the release workflow")
	}
	return pemCertificate([]byte(b.Cert))
}

// rootFile is the part of Sigstore's trusted_root.json read here.
type rootFile struct {
	CAs []struct {
		Chain struct {
			Certificates []struct {
				Raw []byte `json:"rawBytes"`
			} `json:"certificates"`
		} `json:"certChain"`
	} `json:"certificateAuthorities"`
	Logs []struct {
		Key struct {
			Raw []byte `json:"rawBytes"`
		} `json:"publicKey"`
		ID struct {
			KeyID []byte `json:"keyId"`
		} `json:"logId"`
	} `json:"tlogs"`
}

// rekord is the hashedrekord entry Rekor stored.
type rekord struct {
	Kind string `json:"kind"`
	Spec struct {
		Data struct {
			Hash struct {
				Algorithm string `json:"algorithm"`
				Value     string `json:"value"`
			} `json:"hash"`
		} `json:"data"`
		Signature struct {
			Content   string `json:"content"`
			PublicKey struct {
				Content string `json:"content"`
			} `json:"publicKey"`
		} `json:"signature"`
	} `json:"spec"`
}

/*
entryMatches checks the log entry is about these bytes, this signature and
this certificate.

Without it the timestamp proves that *something* was logged, and a bundle could
pair a genuine log entry for one release with the checksums of another.
*/
func entryMatches(body string, sums []byte, sig string, cert *x509.Certificate) error {
	raw, err := base64.StdEncoding.DecodeString(body)
	if err != nil {
		return errors.New("cosign: the log entry is not base64")
	}
	var e rekord
	if err := json.Unmarshal(raw, &e); err != nil || e.Kind != "hashedrekord" {
		return errors.New("cosign: the log entry is not a signature over a hash")
	}
	h := sha256.Sum256(sums)
	if e.Spec.Data.Hash.Algorithm != "sha256" || e.Spec.Data.Hash.Value != hex.EncodeToString(h[:]) {
		return errors.New("cosign: the log entry is for different bytes than this SHA256SUMS")
	}
	if e.Spec.Signature.Content != sig {
		return errors.New("cosign: the log entry is for a different signature")
	}
	logged, err := pemCertificate([]byte(e.Spec.Signature.PublicKey.Content))
	if err != nil || !bytes.Equal(logged.Raw, cert.Raw) {
		return errors.New("cosign: the log entry is for a different certificate")
	}
	return nil
}
