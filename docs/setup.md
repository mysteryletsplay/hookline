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
| `HOOKLINE_WEBAUTHN_RP_ID` and the other `HOOKLINE_WEBAUTHN_…`     | Optional: security keys work on `DOMAIN` without them; see "Security keys (FIDO2/WebAuthn)" below |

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

Recorded are: successful and failed sign-ins (with the reason and, for a
success, the method: `password`, `webauthn` or `webauthn_registration`),
sign-outs, password changes, API key resets, security keys
registered/renamed/deleted/reset, a refused cloned key, changes to the
sign-in policy of an organization, users created/changed/deleted, organizations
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

## Security keys (FIDO2/WebAuthn)

Accounts can sign in with a FIDO2 security key (a USB/NFC key, or a
passkey of the device) as second step after the password. How users
register keys and how an organization makes them mandatory is described in
`docs/usage.md`; this section is what the operator sets up.

### What a key is bound to

A key is registered for one **RP ID**, a domain name, and the browser only
uses it on pages of that domain that are served over **HTTPS**. So HookLine
needs:

- a host name for the dashboard. An IP address does not work as RP ID.
- HTTPS with a certificate the browser trusts. With a certificate warning
  that was clicked away, browsers refuse WebAuthn.
- the exact address users type, as origin (scheme, host and port).

With Docker nothing has to be configured: the RP ID is `DOMAIN` and the
origin is `https://<DOMAIN>`. Set the variables only if that does not fit:

| Variable / `config.json` (`webauthn`)                         | Meaning |
|----------------------------------------------------------------|---------|
| `HOOKLINE_WEBAUTHN_RP_ID` / `rp_id`                            | The domain keys are bound to, without scheme and port: `hookline.example.com`. Empty in `config.json` (and no variable): security keys are switched off. |
| `HOOKLINE_WEBAUTHN_RP_ORIGINS` / `rp_origins`                  | The addresses the dashboard is opened under, separated by commas in the variable. Default: `https://<rp_id>`. Name it when a port is part of the address: `https://hookline.example.com:8443`. |
| `HOOKLINE_WEBAUTHN_RP_DISPLAY_NAME` / `rp_display_name`        | The name the browser shows while it asks for the key. Default: `HookLine`. |
| `HOOKLINE_WEBAUTHN_REQUIRED_FOR_SUPER_ADMIN` / `required_for_super_admin` | Not set (default): a Super Admin needs a key as soon as they have registered one, and cannot delete the last one. `true`: every Super Admin has to register a key at the next sign-in. `false`: a Super Admin is never obliged to have one: a registered key is still asked for at sign-in, but the last one may be deleted. |

```json
"webauthn": {
  "rp_id": "hookline.example.com",
  "rp_display_name": "HookLine",
  "rp_origins": ["https://hookline.example.com"],
  "required_for_super_admin": true
}
```

**Do not change the RP ID later.** Keys registered for the old one cannot
be used for the new one; every user would have to be reset (see below) and
register again. For the same reason, choose the final domain before the
first key is registered. A parent domain is allowed as RP ID
(`example.com` for a dashboard at `hookline.example.com`), but then every
other site below it could ask for the same keys; use the full host name
unless you have a reason.

If an account needs a key (it has one, or its organization requires one)
and the server has no `rp_id`, the sign-in is refused with an error rather
than let through with the password alone. An organization cannot switch the
requirement on while security keys are not configured.

### Offline lab without a public domain

Let's Encrypt cannot issue a certificate for an instance without internet
access, and the self-signed placeholder certificate is not enough. Give the
instance a name and a certificate of your own that the clients trust:

1. Choose a name, e.g. `hookline.lab.internal`, and set `DOMAIN` to it.
2. Make the name resolve on every client: an entry in the internal DNS, or
   a line in the hosts file (`/etc/hosts`,
   `C:\Windows\System32\drivers\etc\hosts`):

   ```
   10.20.0.15   hookline.lab.internal
   ```

3. Create a small certificate authority and a server certificate with the
   name as subject alternative name:

   ```bash
   openssl req -x509 -newkey rsa:4096 -sha256 -days 3650 -nodes -keyout lab-ca.key -out lab-ca.crt -subj "/CN=HookLine Lab CA"
   ```

   ```bash
   openssl req -newkey rsa:2048 -nodes -keyout privkey.pem -out hookline.csr -subj "/CN=hookline.lab.internal"
   ```

   ```bash
   printf "subjectAltName=DNS:hookline.lab.internal\nextendedKeyUsage=serverAuth\n" > san.ext
   ```

   ```bash
   openssl x509 -req -in hookline.csr -CA lab-ca.crt -CAkey lab-ca.key -CAcreateserial -days 825 -sha256 -extfile san.ext -out fullchain.pem
   ```

4. Put `fullchain.pem` and `privkey.pem` where nginx looks for the
   certificate of the domain: `/etc/letsencrypt/live/<DOMAIN>/` in the
   `certbot-conf` volume. nginx mounts that volume read-only, so copy
   them in through the `tls-init` service (run from the directory that
   holds the two files and name the compose file if it is elsewhere),
   then restart nginx. Skip step 3 of this guide
   (`init-letsencrypt.sh`); it needs the internet.

   ```bash
   docker compose run --rm -v "$PWD:/in:ro" --entrypoint sh tls-init -c 'mkdir -p "/etc/letsencrypt/live/$DOMAIN" && cp /in/fullchain.pem /in/privkey.pem "/etc/letsencrypt/live/$DOMAIN/"'
   ```

   ```bash
   docker compose restart nginx
   ```

5. Import `lab-ca.crt` as trusted root certificate authority on every
   client (Windows: *Manage computer certificates → Trusted Root
   Certification Authorities*; macOS: Keychain Access, *Always Trust*;
   Linux/Firefox: the browser's certificate settings). Keep `lab-ca.key`
   offline; whoever has it can issue certificates these clients trust.

The browser must show the page as secure without a warning. Then security
keys work exactly as with a public domain. `http://localhost` is the one
exception browsers make to the HTTPS rule; it is useful for development
(`rp_id` `localhost`, origin `http://localhost:<port>`) and nothing else.

### Lost keys

A user who has lost their only key cannot sign in. Their Org Admin (or a
Super Admin) removes the keys under *Users → Reset keys*; the user then
signs in with the password and, if a key is required, registers a new one
on the spot. When nobody is left who can do that — the only Super Admin
lost the key — reset it on the server:

```bash
docker compose exec backend /app/hookline reset-webauthn --user admin
```

The command removes all keys of the account and ends its sessions; the
password stays as it is. It is written to the audit log
(`webauthn_reset`, `"via": "cli"`), like a reset in the dashboard. Whoever
can run it has access to the database anyway.

### Sessions and API keys

The dashboard no longer works with the permanent API key of the account. A
sign-in creates a session that ends at sign-out or after 12 hours; only its
hash is stored. Sessions live in the database, so they survive a restart of
the backend. A sign-in that is waiting for its key does not: challenges are
kept in memory for five minutes, and after a restart the user starts again
with the password.

API keys are a second way in that asks for no security key. That is
intended, scripts cannot touch a key, but it means a leaked API key gets
around the second factor. An organization that does not use the API can
switch its keys off (*Settings → Security → Disable API keys*), see
`docs/usage.md`.

The old GoPhish interface of the backend (port 3333 without `/api`, not
reachable through the bundled nginx) only knows passwords. It refuses
accounts that have a security key or need one.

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

### Upgrading to 0.3.0

1. Back up the database (the `hookline-db` volume or the MySQL schema)
   and keep `HOOKLINE_ENCRYPTION_KEY` at hand. The migrations have a Down
   path, but a backup is the way back.
2. Get the new images or the new source. On an instance without internet
   access, build the images elsewhere, move them with `docker save` /
   `docker load`, and take the new `docker-compose.yml`, `docker/` and
   `.env.example` along.
3. Compare `.env` with `.env.example`. Nothing new is mandatory:
   `HOOKLINE_AUDIT_LOG_PATH` turns the audit log on, the
   `HOOKLINE_WEBAUTHN_…` variables are only needed when security keys
   should not be bound to `DOMAIN`.
4. Start the stack (`docker compose up -d`). The backend applies the
   migrations and then answers; check `docker compose logs backend`.

What changes for users:

- Everyone signs in once more: the dashboard now uses sessions instead of
  the API key stored in the browser. API keys of scripts keep working.
- Templates, landing pages, sending profiles and recipient groups that
  shared a name within an organization were renamed to `Name (id)`;
  campaigns keep pointing at the right ones. Scripts that look objects up
  by name may need the new name.
- Nobody needs a security key until one is registered or an organization
  requires it. Decide on the domain first (see *Security keys*): keys are
  bound to it.

`migrations_prefix` in `config.json` stays as it is (`db/db_`). The migration files are read
from `<migrations_prefix><db_name>/migrations`, so a custom prefix must point at a directory
laid out like `db/` in this repository.
