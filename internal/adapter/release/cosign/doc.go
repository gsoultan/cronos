// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Checks a release's checksum file against the signature its workflow made.

/*
Package cosign checks that a release's SHA256SUMS was signed by the release
workflow of this repository, at that release's tag.

The release workflow signs with cosign, keyless: GitHub's OIDC token for "the
release workflow of gsoultan/cronos at refs/tags/vX" buys a ten-minute
certificate from Sigstore's Fulcio, the signature is recorded in the Rekor
transparency log, and both go into SHA256SUMS.cosign.bundle beside the
checksums. This package does what `cosign verify-blob` in docs/deploying.md
does, without cosign, so a server that updates itself checks exactly what a
person downloading by hand is told to check:

 1. the certificate chains to Fulcio's root, valid at the moment Rekor
    recorded the signature (the certificate itself expired ten minutes later,
    which is the point of it);
 2. it names this repository's release workflow at this tag, issued by
    GitHub Actions;
 3. its key signed these exact bytes;
 4. Rekor's signed timestamp covers this entry, and the entry is this
    signature over this hash by this certificate.

Standard library only. sigstore-go reads the newer protobuf bundle and not the
format cosign writes with --bundle, and the four checks above are a page of
crypto/x509. The roots are Sigstore's public trusted_root.json, compiled in:
an updater that fetched its own trust anchors from the network it is guarding
against would be checking nothing.

A mirror can re-sign instead. An air-gapped deployment that copies releases
into its own network and signs SHA256SUMS with its own key (cosign sign-blob
--key) gives the public half as CRONOS_UPDATE_KEY, and that key is then the
only thing accepted — see Keyed.
*/
package cosign
