# HookLine — Setup Guide

> ⚠️ **Authorized use only.** Deploy and run HookLine only for phishing-simulation
> and security-awareness training against people/systems you are explicitly
> authorized to test.

## Prerequisites

- A Linux host with Docker and Docker Compose v2+
- A domain name with an **A record** pointing at the host (needed for Let's Encrypt TLS)
- Ports **80** and **443** reachable from the internet (for ACME HTTP-01 + serving)

## 1. Configure

```bash
cp .env.example .env
openssl rand -base64 32          # paste into HOOKLINE_ENCRYPTION_KEY
```

Edit `.env`:

| Variable                                                        | Notes                                                        |
|------------------------------------------------------------------|--------------------------------------------------------------|
| `DOMAIN` / `PUBLIC_URL`                                           | Your phishing/tracking domain                               |
| `CERTBOT_EMAIL`                                                   | Let's Encrypt contact address                               |
| `CERTBOT_STAGING`                                                 | Keep `1` while testing; set `0` for real certs              |
| `HOOKLINE_ENCRYPTION_KEY`                                         | 32-byte base64 AES-256-GCM key — **back this up**. Optional: leave empty to store sensitive fields in plaintext (upstream GoPhish behavior). |
| `HOOKLINE_INITIAL_ADMIN_PASSWORD` / `HOOKLINE_INITIAL_ADMIN_API_TOKEN` | Pin the bootstrap super-admin's password/API key (first run only); leave empty to have a one-time password generated and printed to the log |
| `DB_NAME` / `DB_PATH`                                             | `sqlite3` (default) or `mysql`                               |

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
docker compose exec backend /app/hookline migrate-encryption --dry-run --config=/app/config.json
docker compose exec backend /app/hookline migrate-encryption --config=/app/config.json
```

The `--dry-run` pass only reports counts; nothing is written until you drop that flag. It's
safe to re-run — rows that are already encrypted (or empty) are skipped every time.

> **Current gap:** the Docker image doesn't yet generate `/app/config.json` from `.env`
> automatically (tracked separately — see the repo's known-gaps notes). Until that lands,
> run `hookline` and `hookline migrate-encryption` with an explicit `--config` pointing at
> a real `config.json` (e.g. mount one into the container, or run the binary directly on
> the host against your `DB_PATH`). `HOOKLINE_ENCRYPTION_KEY` itself works today regardless —
> only the *path to config.json* needs to be supplied by hand for now.

## 2. Launch

```bash
cd docker
docker compose up -d
```

## 3. Issue TLS certificate (first run)

```bash
./certbot/init-letsencrypt.sh
```

Once you've confirmed staging certs work, set `CERTBOT_STAGING=0` in `.env`, remove the
staging cert, and re-run the script for a trusted certificate.

## 4. Log in

Open `https://<DOMAIN>/` and sign in with the super-admin credentials from `.env`.

---

## MySQL instead of SQLite

There is no PostgreSQL driver — HookLine inherits GoPhish's two supported
backends, `sqlite3` (default) and `mysql`. Set in `.env`:

```
DB_NAME=mysql
DB_PATH=hookline:CHANGEME@tcp(db:3306)/hookline?charset=utf8&parseTime=True
```

Then add a `db:` service (mysql:8) to `docker/docker-compose.yml` and
list it under `backend.depends_on`. _(Compose snippet: TODO once backend DB wiring lands.)_

## Backups

- Database volume: `hookline-db`
- Encryption key: `HOOKLINE_ENCRYPTION_KEY` (store separately from the DB backup)
- TLS material: `certbot-conf` volume
