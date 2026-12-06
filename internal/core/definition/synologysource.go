// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A Synology Office spreadsheet datasource: its id and the account it reads as.

package definition

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// DriverSynologyOffice is the driver a Synology Office spreadsheet is read
// with: through DSM's own Synology Drive, or through Synology's Spreadsheet API.
const DriverSynologyOffice = "synology-office"

// officeID is the shape of a Synology Office file id: the segment after /oo/r/.
var officeID = regexp.MustCompile(`^[A-Za-z0-9]{16,}$`)

/*
OfficeID is the spreadsheet id in a Synology Office source's uri.

The link Synology Office shows — `https://nas.acme.lan:5001/oo/r/<id>` — or the
id alone. A link with a #tid= on the end is the same spreadsheet open on
another tab, and reads the same.
*/
func (d DataSource) OfficeID() (string, error) {
	uri := strings.TrimSpace(d.URI)
	if officeID.MatchString(uri) {
		return uri, nil
	}
	if _, rest, ok := strings.Cut(uri, "/oo/r/"); ok {
		id, _, _ := strings.Cut(rest, "/")
		id, _, _ = strings.Cut(id, "?")
		id, _, _ = strings.Cut(id, "#")
		if officeID.MatchString(id) {
			return id, nil
		}
	}
	return "", fmt.Errorf("%w: source %q has uri %q, which is neither a Synology Office "+
		"link (…/oo/r/<id>) nor a spreadsheet id", ErrInvalid, d.Name, d.URI)
}

// SynologyAccount is what a Synology Office source signs in with, and where.
type SynologyAccount struct {
	Username, Password string
	// API is the Spreadsheet API container, `http://nas.acme.lan:8791`, or
	// empty to read through DSM itself.
	API string
	// DSM is the DiskStation's address, `https://nas.acme.lan:5001`.
	DSM string
	// DSM is the DiskStation the container signs in to, as the API wants it:
	// a host with its port, and the protocol apart.
	Host, Protocol string
}

/*
ParseSynologyAccount reads `username=…;password=…;dsm=…`, with `api=…` when the
spreadsheet is read through the Spreadsheet API container.

Without api, cronos signs in to DSM and has Synology Drive export the
spreadsheet as .xlsx, which needs nothing on the NAS beyond Synology Office.
The container is the other way, for those who already run it.

The two addresses live in the credential, beside the password, and not in the
definition. Both are where the password goes: `api` receives it, and `dsm` is
the DiskStation that server forwards it to. Somebody who may edit a definition
is not necessarily somebody who may read the secret it names, and a field they
could point at their own server would hand them the password the secret exists
to keep from them. Bound to the password, the addresses change only with it.
Which way the sheet is read is bound with them, by the presence of api.
*/
func ParseSynologyAccount(s string) (SynologyAccount, error) {
	pairs := map[string]string{}
	for _, field := range strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == '\n' }) {
		k, v, ok := strings.Cut(strings.TrimSpace(field), "=")
		if !ok {
			return SynologyAccount{}, fmt.Errorf("%w: credentials hold a field with no '='", ErrInvalid)
		}
		pairs[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	for k := range pairs {
		switch k {
		case "username", "password", "api", "dsm":
		default:
			return SynologyAccount{}, fmt.Errorf(
				"%w: credentials hold %s, and take username, password, api and dsm", ErrInvalid, k)
		}
	}
	a := SynologyAccount{Username: pairs["username"], Password: pairs["password"], API: pairs["api"]}
	if a.Username == "" || a.Password == "" || pairs["dsm"] == "" {
		return SynologyAccount{}, fmt.Errorf(
			"%w: credentials need username, password and dsm", ErrInvalid)
	}
	if _, set := pairs["api"]; set && a.API == "" {
		return SynologyAccount{}, fmt.Errorf(
			"%w: credentials' api is empty — leave it out to read through Synology Drive", ErrInvalid)
	}
	if u, err := url.Parse(a.API); a.API != "" &&
		(err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "") {
		return SynologyAccount{}, fmt.Errorf(
			"%w: credentials' api must be the Spreadsheet API's address, http:// or https://", ErrInvalid)
	}
	dsm, err := url.Parse(pairs["dsm"])
	if err != nil || (dsm.Scheme != "http" && dsm.Scheme != "https") || dsm.Host == "" {
		return SynologyAccount{}, fmt.Errorf(
			"%w: credentials' dsm must be the DiskStation's address, as https://nas.acme.lan:5001", ErrInvalid)
	}
	a.API = strings.TrimSuffix(a.API, "/")
	a.Host, a.Protocol = dsm.Host, dsm.Scheme
	a.DSM = dsm.Scheme + "://" + dsm.Host
	return a, nil
}
