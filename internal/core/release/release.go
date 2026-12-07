// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Release is one published version and the files it ships.

package release

import "time"

/*
Release is one version as the feed lists it.

Installable only when it carries both halves of its proof: the checksum file
and the signature over it. A release without them — a draft that failed
half-way and was published by hand, or a tag nobody built — is listed so the
page can say it exists, and is never offered.
*/
type Release struct {
	Version   Version   `json:"version"`
	Published time.Time `json:"published"`
	// Notes is the release's description as written, Markdown.
	Notes string `json:"notes"`
	// Page is where a person reads it.
	Page string `json:"page"`
	// Assets maps a file's name to where it is downloaded from. Kept with the
	// check, because installing downloads from the addresses the check proved.
	Assets map[string]string `json:"assets,omitempty"`
}

// The two files every installable release carries.
const (
	Checksums = "SHA256SUMS"
	Signature = "SHA256SUMS.cosign.bundle"
)

// Installable says whether the release carries its checksums and signature.
func (r Release) Installable() bool {
	return r.Assets[Checksums] != "" && r.Assets[Signature] != ""
}

// Archive is the file name of the archive for one edition and platform, as
// .goreleaser.yaml names it: cronos_2.0.0_linux_amd64.tar.gz.
func (r Release) Archive(project, goos, goarch string) string {
	return project + "_" + r.Version.String()[1:] + "_" + goos + "_" + goarch + ".tar.gz"
}
