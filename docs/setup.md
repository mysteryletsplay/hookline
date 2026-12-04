# HookLine — Setup Guide

> ⚠️ **Authorized use only.** Deploy and run HookLine only for phishing-simulation
> and security-awareness training against people/systems you are explicitly
> authorized to test.

## Prerequisites

- A Linux host with Docker and Docker Compose v2+
- A domain name with an **A record** pointing at the host (needed for Let's Encrypt TLS)
- Ports **80** and **443** reachable from the internet (for ACME HTTP-01 + serving)

## 1. Configure

All commands below are run from the repository root (where `docker-compose.yml` and `.env` live).

```bash
cp .env.example .env
```

```bash
openssl rand -base64 32          # paste into HOOKLINE_ENCRYPTION_KEY
```

Edit `.env`:

| Variable                                                        | Notes                                                        |
|------------------------------------------------------------------|--------------------------------------------------------------|
| `DOMAIN`                                                          | The domain the stack is served on (required)                 |
| `CERTBOT_EMAIL`                                                   | Let's Encrypt contact address                               |
| `CERTBOT_STAGING`                                                 | Keep `1` while testing; set `0` for real certs              |
| `HOOKLINE_ENCRYPTION_KEY`                                         | 32-byte base64 AES-256-GCM key — **back this up**. Optional: leave empty to store sensitive fields in plaintext (upstream GoPhish behavior). |
| `HOOKLINE_INITIAL_ADMIN_PASSWORD` / `HOOKLINE_INITIAL_ADMIN_API_TOKEN` | Pin the bootstrap super-admin's temporary password / API key (first run only); leave the password empty to have one generated and printed to the backend log |
| `HOOKLINE_DB_NAME` / `HOOKLINE_DB_PATH`                           | Leave empty for SQLite in the `hookline-db` volume; see "MySQL instead of SQLite" below |
| `HOOKLINE_AUDIT_LOG_PATH`                                         | Optional: a file path turns the audit log on, e.g. `/data/audit.log`; see "Audit log" below |

> Losing `HOOKLINE_ENCRYPTION_KEY` makes all encrypted fields permanently unrecoverable — there is no
> recovery path, by design (otherwise the key wouldn't be protecting anything). Back it up somewhere
> separate from the database backup.

### Encryption at rest

`HOOKLINE_ENCRYPTION_KEY` turns on AES-256-GCM encryption for SMTP/IMAP sending-profile
credentials and for data a target typed into a cloned landing page (captured credentials).
It's entirely opt-in — HookLine runs fine without it, same as upstream GoPhish.

**New install:** generate a key before the first `docker compose up -d` and it applies from
the very first write; there's nothing else to do.

**Existing install, turning encryption on later:** set the key, restart the stack, then run
the one-time backfill so data written before the key existed gets encrypted too:

```bash
docker compose exec backend /app/hookline migrate-encryption --dry-run
```

```bash
docker compose exec backend /app/hookline migrate-encryption
```

The `--dry-run` pass only reports counts; nothing is written until you drop that flag. It's
safe to re-run — rows that are already encrypted (or empty) are skipped every time.

The backend checks the key when it starts and **refuses to start** if the key is malformed,
if the database already holds encrypted values but no key is set, or if the key is not the
one that data was encrypted with. That is intentional: running on anyway would mean
campaigns that cannot be loaded and captured events that are silently not stored.

## 2. Launch

```bash
docker compose up -d
```

The stack answers on `https://<DOMAIN>/` straight away, using a **self-signed placeholder
certificate** (your browser will warn about it) until step 3 has issued a real one.

## 3. Issue TLS certificate (first run)

```bash
./docker/certbot/init-letsencrypt.sh
```

The script requests the certificate over HTTP-01 and restarts nginx so it picks the new
certificate up. Once you've confirmed staging certs work, set `CERTBOT_STAGING=0` in `.env`
and re-run the script for a trusted certificate. Renewal is automatic (the `certbot`
service renews, nginx reloads every six hours).

## 4. Log in

Open `https://<DOMAIN>/` and sign in as **`admin`** with the password from
`HOOKLINE_INITIAL_ADMIN_PASSWORD`, or, if you left that empty, the one printed in the log:

```bash
docker compose logs backend | grep "Please login"
```

That password is temporary: the first sign-in asks you to choose a new one before it lets
you in. (Until you have done so, the temporary password is re-applied at every backend start.)

## 5. Point campaigns at the phishing server

nginx routes by path on the one domain:

| Path                              | Goes to                                  |
|-----------------------------------|------------------------------------------|
| `/landing…`, `/track…`, `/report…` | Phishing/tracking server (landing pages, open tracking, report links) |
| `/api/…`                          | Admin REST API                           |
| everything else                   | React dashboard                          |

So every campaign's **URL** must be `https://<DOMAIN>/landing`. Responses under the phishing
paths carry a sandboxing `Content-Security-Policy`, which keeps a landing page's scripts
away from the dashboard's session although both live on the same domain.

---

## MySQL instead of SQLite

There is no PostgreSQL driver — HookLine inherits GoPhish's two supported
backends, `sqlite3` (default) and `mysql`. Set in `.env`:

```
HOOKLINE_DB_NAME=mysql
HOOKLINE_DB_PATH=hookline:CHANGEME@tcp(db:3306)/hookline?charset=utf8&parseTime=True
```

The Compose file does not ship a MySQL service. Add a `db:` service (e.g. `mysql:8`) on the
`hookline` network, or point `HOOKLINE_DB_PATH` at an existing server.

MySQL 5.7+/8 must run **without** `NO_ZERO_DATE` / `NO_ZERO_IN_DATE` in its `sql_mode`,
otherwise the migrations inherited from GoPhish fail on first start
(`Incorrect datetime value: '0000-00-00'`). For the official image:

```yaml
  db:
    image: mysql:8.4
    command: --sql-mode=ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
```

On MySQL the first emails of a campaign can leave up to a minute after launch (MySQL rounds
the send time to whole seconds, so they are picked up by the next scheduler tick).

## Running without Docker

```bash
go build -o hookline ./cmd/hookline
```

```bash
./hookline
```

Run it from the repository root: it reads `config.json`, `VERSION`, the migrations in `db/`
and static assets relative to the working directory. `config.json` keeps the SQLite database
in `./hookline.db`; `HOOKLINE_DB_NAME` / `HOOKLINE_DB_PATH` override it. The admin API listens
on `:3333`, the phishing server on `:8080`. Put a TLS-terminating reverse proxy in front of
both, and do not expose port 3333 to the internet.

## Audit log

HookLine can keep a record of who did what: one JSON object per line
(JSON Lines), appended to a file that only the backend's user can read
(mode `0600`). It is off by default. Turn it on with
`HOOKLINE_AUDIT_LOG_PATH=/data/audit.log` in `.env`, or in `config.json`:

```json
"audit_log": { "enabled": true, "path": "audit.log" }
```

Recorded are: successful and failed sign-ins (with the reason), password
changes, API key resets, users created/changed/deleted, organizations
created/changed/deleted, a Super Admin entering an organization, campaigns
created/launched/completed/deleted and PDF/Excel exports.

```json
{"time":"2026-12-05T09:14:03Z","event":"campaign_exported","outcome":"success","organization_id":3,"actor":{"id":7,"username":"m.weber","role":"auditor"},"target":{"type":"campaign","id":42,"name":"Q4 Payroll"},"source_ip":"10.0.0.12","details":{"format":"pdf"}}
```

Every entry carries the `organization_id` it happened in, so the file can
be split per customer (`jq 'select(.organization_id == 3)' audit.log`).
Passwords, API keys and campaign results are never written to it. The file
is instance-wide and is not readable through the dashboard or the API;
treat it like the database. HookLine only appends: rotate it with
`logrotate` (`copytruncate`) or ship it to your log collector. If the file
cannot be opened at start, the backend refuses to start rather than run
without the log you asked for.

Behind the bundled nginx the `source_ip` is taken from the forwarded
client address; without a reverse proxy it is the connecting address.

## IMAP with OAuth2 (Microsoft 365, Google)

Microsoft 365 and Google no longer accept a password for IMAP. The
reporting mailbox (*Settings → Reporting mailbox*) can sign in with OAuth2
instead. Requirements:

- `HOOKLINE_ENCRYPTION_KEY` is set (see *Encryption at rest*). The client
  secret and the tokens are only ever stored encrypted; without a key the
  settings are refused.
- The dashboard is reached over HTTPS under a fixed name. The redirect URI
  to register with the provider is
  `https://<DOMAIN>/api/imap/oauth/callback`; the settings page shows it.
- The **HookLine server** reaches the provider: `login.microsoftonline.com`
  (Microsoft) or `accounts.google.com` and `oauth2.googleapis.com`
  (Google), plus the IMAP server (`outlook.office365.com:993`,
  `imap.gmail.com:993`). `HTTPS_PROXY` is honoured for the token requests,
  not for IMAP. An instance without internet access cannot use OAuth2; use
  a mailbox with password sign-in there.

**Microsoft 365** — in Entra ID, *App registrations → New registration*:
platform *Web* with the redirect URI above; under *API permissions* add the
delegated permission `IMAP.AccessAsUser.All` (Office 365 Exchange Online)
and `offline_access`; create a client secret. Enter the directory (tenant)
ID, the application (client) ID and the secret in HookLine. IMAP must be
enabled for the mailbox.

**Google** — in the Google Cloud console create an OAuth client of type
*Web application* with the redirect URI above; the consent screen needs the
scope `https://mail.google.com/`. Enter the client ID and secret in
HookLine.

Then choose *Save and connect account* and sign in **as the mailbox**. The
provider sends the browser back to the settings page; from then on HookLine
renews the access token by itself. *Disconnect* deletes the stored tokens.
Changing the provider, tenant, client or mailbox address also discards
them, and the account has to be connected again. When a client secret
expires (Microsoft: after at most two years), enter the new one and
connect again.

## Backups

- Database volume: `hookline-db`
- Encryption key: `HOOKLINE_ENCRYPTION_KEY` (store separately from the DB backup)
- Audit log, if enabled: the file at `HOOKLINE_AUDIT_LOG_PATH`
- TLS material: `certbot-conf` volume

## Upgrading an existing installation

Back up the database first, then start the new version: it applies every pending database
migration on start, and there is no manual step. This also holds for a database that was
created by GoPhish 0.12.1 or by HookLine up to 0.2.0, whose migrations were recorded by an
older migration library; the new one continues from the version stored in the
`goose_db_version` table.

`migrations_prefix` in `config.json` stays as it is (`db/db_`). The migration files are read
from `<migrations_prefix><db_name>/migrations`, so a custom prefix must point at a directory
laid out like `db/` in this repository.
