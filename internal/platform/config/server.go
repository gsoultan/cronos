// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Server is everything cronosd needs to start.

package config

import (
	"os"
	"strings"
	"time"
)

// Server is everything cronosd needs to start.
type Server struct {
	Addr string
	// Definitions is a directory of YAML.
	Definitions string
	// SecretsDir is a directory of files, one per secret, as Docker secrets
	// and Kubernetes projected volumes produce. Empty means the environment
	// alone.
	SecretsDir string
	/*
	   SecretsKey seals the secrets people store through the portal — a Mapbox
	   token, a warehouse password. The store holds only what it sealed, so a
	   backup of the database is not a backup of the passwords in it.

	   No default and never generated on its own: a key that appeared by itself
	   on one boot would be a different key on the next, and every stored
	   secret would be unreadable. First-run setup writes one down. Without one
	   the portal says where to set it and stores nothing.
	*/
	SecretsKey []byte
	// PreviousSecretsKeys open what they sealed and seal nothing. Startup seals
	// those values again under SecretsKey, so a retired key can be removed
	// once one boot has run with both.
	PreviousSecretsKeys [][]byte
	/*
	   SharedSecrets are the deployment secrets every project may read, when
	   this process serves several.

	   Only these. The environment and the secrets directory are the
	   deployment's, and a project naming one of them is otherwise a way for one
	   customer's editor to send another customer's password to a host of their
	   choosing — see secret.Only. A single-project deployment is unaffected:
	   there is nobody else's to read.
	*/
	SharedSecrets []string
	// Audit is "log" or "off".
	Audit string
	// BehindProxy trusts X-Forwarded-For for rate limiting.
	BehindProxy bool
	// Retention is how long run history is kept. Zero means for ever.
	Retention time.Duration
	// Driver and DSN say where rows live. "sqlite" and a path is the
	// development answer; "postgres" and a URL is the deployed one.
	Driver string
	DSN    string
	// SigningKey signs embed tokens. No default — a default signing key is a
	// shared trust root across every deployment that forgot to set one.
	SigningKey []byte
	/*
	   Unconfigured means no signing key was found in the environment or in a
	   file, so this deployment has never been set up. The server serves
	   /v1/setup and nothing else until it is.

	   A field rather than an error, because "not configured yet" and "the
	   configuration is wrong" want different answers and a caller that gets an
	   error for both cannot tell them apart.
	*/
	Unconfigured bool
	// FromFile records that some of this came from a configuration file, so the
	// startup line can say which file — "why is it using the old value" is a
	// support question a path in the log answers.
	FromFile bool
	/*
	   PreviousKeys are verified against and never signed with, so a key can be
	   rotated without ending every session and every embedded reader's token
	   at once. Drop a key from here once MaxLifetime has passed since the
	   rotation — nothing it signed can still be valid.
	*/
	PreviousKeys [][]byte
	/*
	   EmbedKey signs embed tokens, and is the key a host application is given.

	   Separate from SigningKey because a host's backend signs with it: one key
	   for both let whoever held it sign a portal session — see token.Signer.For.
	   Absent, embed tokens are signed with SigningKey as they always were, and
	   startup says so.
	*/
	EmbedKey []byte
	// PreviousEmbedKeys are embed keys verified against and never signed with,
	// for a rotation — and, once, for moving hosts off the signing key.
	PreviousEmbedKeys [][]byte
	// Origins are the host pages allowed to embed. No wildcard; see api.CORS.
	Origins []string
	// AdminKey enables the management API. Absent means the server is
	// read-only, and its endpoints are not mounted at all.
	AdminKey []byte
	// Org and Project are who the admin key acts as. One project, because the
	// file store holds one — see api.AdminKey.
	Org string
	// Projects is `org/project,org/project`. Empty means the single one.
	Projects string
	Project  string
	// StoreDSN puts definitions in a database instead of a directory. Empty
	// keeps the file store, which is one project — see api.AdminKey.
	StoreDSN    string
	StoreDriver string
	// Deliveries is where the file channel writes. Empty disables it.
	Deliveries string
	/*
	   Scheduler arms schedules when true.

	   Off by default, because a deployment should choose to send things on a
	   timer rather than discover that it does. Safe on every replica: they
	   elect one leader per project through the store, and the others arm
	   nothing and wait.

	   It was not safe, and the comment here used to say so — two instances both
	   running the same bursts deliver every customer two documents, so which
	   one schedules was "a deployment decision". That is a rule held in
	   somebody's head, and the two ways to get it wrong are both quiet: set it
	   twice and the recipient notices, forget it and the recipient notices a
	   month later.
	*/
	Scheduler bool
	/*
	   ViewOnly makes this process a worker's: viewers sign in and read reports,
	   and everything the platform manages is refused, because the worker's copy
	   of it is replaced by the next sync. Set by cronos-worker, not by hand.
	*/
	ViewOnly bool
	// Worker is the name of the worker this process serves on, so a source
	// naming it is opened here. RelayAddr and RelayToken are where, on
	// loopback only, the worker hands it the platform's queries for them.
	// All three are set by cronos-worker.
	Worker     string
	RelayAddr  string
	RelayToken string
	/*
	   SchedulerTick is how often armed schedules are checked. Zero is a minute.

	   Cron resolves to the minute, so a tick of a minute means a schedule due
	   at 06:00 fires somewhere in the minute after — wherever the process
	   happened to start within it. A deployment that wants statements out at
	   06:00 rather than "some time past six" sets this lower and pays for it in
	   wake-ups, which is the trade to make deliberately rather than to inherit.
	*/
	SchedulerTick time.Duration
	/*
	   ExplainSlow is how long a report's query takes before Cronos asks its
	   database how it planned it. Half a second unless set; "off" turns plan
	   reading off.

	   Reading a plan never runs the query, and each statement is read at most
	   every few hours, on one connection at a time — but it is still a
	   statement Cronos sends that a report did not, and a deployment whose
	   databases are watched for anything unexpected may want none.
	*/
	ExplainSlow time.Duration
	/*
	   MetricsAddr moves /v1/metrics to an address of its own.

	   Empty serves it on the main listener, which is where it has always been
	   and what every existing scrape config expects. Set — "127.0.0.1:9090",
	   say — it is served there and nowhere else.

	   Worth having because the exposition is not nothing: route names, request
	   volumes by status, and how many scheduled runs and deliveries failed.
	   No customer data and no report names, but on a public API it is a running
	   commentary on somebody's business. The admin key is the wrong answer —
	   that credential can publish definitions, and a Prometheus scraper should
	   not hold one.
	*/
	MetricsAddr string
	SMTP        SMTP
	// Portal is where the portal is served, for links in email. A separate
	// origin from the API in every real deployment — the portal is a static
	// build behind a CDN — so it cannot be derived from the listen address.
	Portal  string
	S3      S3
	SFTP    SFTP
	Webhook Webhook
	AI      AI
	Update  Update
	// Tiles is the deployment's own map tile server, for basemaps drawn with
	// provider: self-hosted. Empty means none.
	Tiles Tiles
	// GoogleSheetsAPI is where Google Sheets sources reach the Sheets API.
	// Empty is Google's own. An operator's setting rather than a definition's,
	// because an access token goes wherever it points.
	GoogleSheetsAPI string
	// SeedSource names which datasource the seed applies to. Required when
	// several are defined: the seed runs DDL, and picking one would be a guess.
	SeedSource string
	// Seed is a .sql file applied at startup. Development only: it exists so
	// an in-memory database has something in it, and a deployment that points
	// this at a real DSN is running DDL on every restart.
	Seed string
}

// Load reads the environment, filling in the defaults that are safe to have.
func Load() (Server, error) {
	s := Server{
		Addr:        env("CRONOS_ADDR", ":8787"),
		Definitions: env("CRONOS_DEFINITIONS", "examples"),
		Driver:      env("CRONOS_DRIVER", "sqlite"),
		// Shared cache rather than a bare :memory:. Each pooled connection to
		// a plain in-memory SQLite gets its own empty database, so the seed
		// lands on one connection and every concurrent request afterwards
		// finds no tables.
		DSN:        env("CRONOS_DSN", "file:cronos?mode=memory&cache=shared"),
		SigningKey: []byte(os.Getenv("CRONOS_SIGNING_KEY")),
		// Comma-separated, oldest or newest first makes no difference: they
		// are all tried and none is minted with.
		PreviousKeys:      keys(os.Getenv("CRONOS_SIGNING_KEY_PREVIOUS")),
		EmbedKey:          []byte(os.Getenv("CRONOS_EMBED_KEY")),
		PreviousEmbedKeys: keys(os.Getenv("CRONOS_EMBED_KEY_PREVIOUS")),
		Seed:              os.Getenv("CRONOS_SEED"),
		SeedSource:        os.Getenv("CRONOS_SEED_SOURCE"),
		AdminKey:          []byte(os.Getenv("CRONOS_ADMIN_KEY")),
		// Where ${secret:name} is looked up. Files first when a directory is
		// given, because a mounted file is not visible in /proc to everything
		// running as the same user and does not appear in a crash dump.
		SecretsDir: os.Getenv("CRONOS_SECRETS_DIR"),
		// What seals the secrets stored in the portal, and the keys it is
		// rotating away from. Comma-separated, like the signing key's.
		SecretsKey:          []byte(os.Getenv("CRONOS_SECRETS_KEY")),
		PreviousSecretsKeys: keys(os.Getenv("CRONOS_SECRETS_KEY_PREVIOUS")),
		SharedSecrets:       names(os.Getenv("CRONOS_SHARED_SECRETS")),
		// Where the audit trail goes. "log" by default rather than off: a
		// product whose claim is governed access to somebody else's customers'
		// data, shipping with nothing recorded unless it is switched on, has
		// no answer to the one question an auditor asks. An operator who does
		// not want it says so.
		Audit: env("CRONOS_AUDIT", "log"),
		// Whether X-Forwarded-For may be believed. Only true where something
		// in front sets it, because a caller can send whatever it likes and a
		// rate limit keyed by that is not a limit.
		BehindProxy: os.Getenv("CRONOS_BEHIND_PROXY") == "1",
		// How long run history is kept. Zero is for ever, which is the
		// default: how long a business must be able to show what it sent its
		// customers is a legal question with a different answer in every
		// jurisdiction, and deleting at ninety days by default would be this
		// product answering it on their behalf.
		Retention: duration("CRONOS_HISTORY_RETENTION"),
		Org:       env("CRONOS_ORG", "default"),
		// The projects one process serves, as org/project pairs. Empty is the
		// ordinary deployment: the single project named above, with its
		// definitions where they have always been.
		Projects:      os.Getenv("CRONOS_PROJECTS"),
		Project:       env("CRONOS_PROJECT", "default"),
		StoreDSN:      os.Getenv("CRONOS_STORE_DSN"),
		StoreDriver:   env("CRONOS_STORE_DRIVER", "postgres"),
		Deliveries:    env("CRONOS_DELIVERIES", "deliveries"),
		Scheduler:     os.Getenv("CRONOS_SCHEDULER") == "1",
		ViewOnly:      os.Getenv("CRONOS_VIEW_ONLY") == "1",
		Worker:        os.Getenv("CRONOS_WORKER_NAME"),
		RelayAddr:     os.Getenv("CRONOS_RELAY_ADDR"),
		RelayToken:    os.Getenv("CRONOS_RELAY_TOKEN"),
		SchedulerTick: duration("CRONOS_SCHEDULER_TICK"),
		ExplainSlow:   explainSlow(os.Getenv("CRONOS_EXPLAIN_SLOW")),
		MetricsAddr:   os.Getenv("CRONOS_METRICS_ADDR"),
		Portal:        strings.TrimRight(os.Getenv("CRONOS_PORTAL_URL"), "/"),
		// For an egress proxy that fronts Google, or a stand-in under test.
		GoogleSheetsAPI: os.Getenv("CRONOS_GOOGLE_SHEETS_API"),
		SMTP: SMTP{
			Host: os.Getenv("CRONOS_SMTP_HOST"), From: os.Getenv("CRONOS_SMTP_FROM"),
			Username: os.Getenv("CRONOS_SMTP_USER"), Password: os.Getenv("CRONOS_SMTP_PASSWORD"),
		},
		S3: S3{
			Endpoint: os.Getenv("CRONOS_S3_ENDPOINT"), Region: os.Getenv("CRONOS_S3_REGION"),
			AccessKey: os.Getenv("CRONOS_S3_ACCESS_KEY"), SecretKey: os.Getenv("CRONOS_S3_SECRET_KEY"),
		},
		SFTP: SFTP{
			Addr: os.Getenv("CRONOS_SFTP_ADDR"), User: os.Getenv("CRONOS_SFTP_USER"),
			Password: os.Getenv("CRONOS_SFTP_PASSWORD"), KeyFile: os.Getenv("CRONOS_SFTP_KEY_FILE"),
			KnownHosts: os.Getenv("CRONOS_SFTP_KNOWN_HOSTS"), Root: os.Getenv("CRONOS_SFTP_ROOT"),
		},
		Webhook: Webhook{
			Secret: os.Getenv("CRONOS_WEBHOOK_SECRET"),
			Hosts:  hosts(os.Getenv("CRONOS_WEBHOOK_HOSTS")),
		},
		AI: AI{
			Provider: env("CRONOS_AI_PROVIDER", "anthropic"),
			APIKey:   os.Getenv("CRONOS_AI_API_KEY"),
			Model:    os.Getenv("CRONOS_AI_MODEL"),
			BaseURL:  os.Getenv("CRONOS_AI_BASE_URL"),
		},
		Update: updateFrom(),
		Tiles: Tiles{
			URL:         os.Getenv("CRONOS_TILES_URL"),
			Attribution: os.Getenv("CRONOS_TILES_ATTRIBUTION"),
			MaxZoom:     atoi(os.Getenv("CRONOS_TILES_MAX_ZOOM")),
		},
	}
	if origins := os.Getenv("CRONOS_ORIGINS"); origins != "" {
		s.Origins = strings.Split(origins, ",")
	}
	/*
	   Then the file, for whatever the environment left unset.

	   After, not before, and that ordering is the whole compatibility story: a
	   deployment that sets CRONOS_SIGNING_KEY never reads a file and behaves
	   exactly as it did before this existed, so there is no deployment whose
	   behaviour this changes.
	*/
	if file, found, err := ReadFile(Path()); err != nil {
		return Server{}, err
	} else if found {
		file.fill(&s)
		s.FromFile = true
	}

	if len(s.SigningKey) == 0 {
		/*
		   No key anywhere, so this deployment has never been set up.

		   Reported rather than returned as a failure. It used to be an error
		   because there was nothing a server could usefully do without a key;
		   there is now — serve /v1/setup, and nothing else, until somebody
		   provides one. boot decides that, because whether an unconfigured
		   server should wait or refuse is a question about the deployment and
		   not about the environment.

		   Still never generated silently. A key that appears on its own
		   invalidates every token on the next restart, and one defaulted in
		   the source is the same key as every other deployment's — setup
		   generates one and writes it down, which is a different thing.
		*/
		s.Unconfigured = true
	}
	return s, nil
}

// keys splits a comma-separated list of signing keys, dropping empties so a
// trailing comma is not a zero-length key the signer then refuses.
func keys(raw string) [][]byte {
	var out [][]byte
	for _, k := range strings.Split(raw, ",") {
		if k = strings.TrimSpace(k); k != "" {
			out = append(out, []byte(k))
		}
	}
	return out
}

// names splits a comma-separated list of secret names, dropping empties.
func names(raw string) []string {
	var out []string
	for _, n := range strings.Split(raw, ",") {
		if n = strings.TrimSpace(n); n != "" {
			out = append(out, n)
		}
	}
	return out
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// SMTP is the mail relay, if one is configured.
//
// A channel with no host is not registered rather than registered and always
// failing. A schedule delivering via a channel nobody configured should say
// "no channel named email" at publish, not at six in the morning.
type SMTP struct {
	Host     string
	From     string
	Username string
	Password string
}

// S3 is object storage, if it is configured.
type S3 struct {
	Endpoint  string
	Region    string
	AccessKey string
	SecretKey string
}

// Configured reports whether there is enough to register the channel.
func (s SMTP) Configured() bool { return s.Host != "" && s.From != "" }

// Configured reports whether there is enough to register the channel.
func (s S3) Configured() bool { return s.AccessKey != "" && s.SecretKey != "" }

// explainSlow reads CRONOS_EXPLAIN_SLOW: a duration, "off", or half a second
// when unset or unreadable. Zero means off.
func explainSlow(raw string) time.Duration {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return 500 * time.Millisecond
	case "off", "0":
		return 0
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return 500 * time.Millisecond
	}
	return d
}

// duration reads a Go duration from the environment, or zero.
//
// A bad value is zero rather than an error, and the difference matters: this
// one governs deletion, and a typo that stopped the server would be safer than
// a typo that deleted more than somebody meant.
func duration(key string) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return 0
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return 0
	}
	return d
}
