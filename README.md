# HookLine

A modern, open-source **phishing simulation & security-awareness platform**. HookLine builds on
[GoPhish](https://github.com/gophish/gophish) and takes over parts of
[Gophish-NG](https://github.com/raginx/gophish-ng); see [NOTICE.md](NOTICE.md) for what comes from where.

> ⚠️ **Authorized use only.** HookLine is a defensive security-awareness training tool.
> Run simulations **only** against people and systems you are explicitly authorized to test.

## Features

- Multi-tenant: one **organization** per company with its own users, recipients, templates and campaigns; a root account sees all and can work inside each
- Sign-in with **FIDO2/WebAuthn security keys** as second step, mandatory per organization if wanted; expiring dashboard sessions
- AES-256-GCM encryption for sensitive fields at rest (idea taken from Anglerphish, implemented independently)
- Modern **React + TypeScript + Tailwind** dashboard (replaces the legacy UI)
- Recharts-based campaign reporting dashboard (funnel, per-department stats, recipient drill-down, timeline)
- Pre-built attack-scenario template library (payroll, IT reset, CEO fraud, parcel, QRishing, generic harvester)
- Classical link-tracking (click/open/submit) for every template, including the payroll scenario
- Attachments with **open tracking**: upload your own Excel, Word or PowerPoint file — with or without macros — carrying
  a linked picture or a macro that requests `…/track/attachment`, and HookLine records who opened it. The old binary
  Office formats, programs and active content are refused. See [docs/usage.md](docs/usage.md#attachments)
- Awareness module: "You were phished" landing pages + optional quiz + follow-up email
- In-app Attack Playbook (operator guidance)
- PDF + Excel report export
- One-command deploy: Docker Compose + Nginx + automatic TLS (Let's Encrypt)

## Quick start

```bash
cp .env.example .env         # then edit values (DOMAIN, admin password, encryption key...)
docker compose up -d         # from the repository root
```

The stack comes up on `https://<DOMAIN>/` with a self-signed placeholder certificate until you
issue a real one with `./docker/certbot/init-letsencrypt.sh`. The first sign-in as `admin` asks
for a new password.

See [docs/setup.md](docs/setup.md) for the full setup guide and
[docs/usage.md](docs/usage.md) for operator usage.

## Repository layout

| Path         | Purpose                                             |
|--------------|-----------------------------------------------------|
| `cmd/`       | Go entrypoint(s)                                    |
| `internal/`  | Go backend logic (forked + extended), incl. the built-in attack template library (`internal/library`) |
| `frontend/`  | React app (Vite + Tailwind + TypeScript)            |
| `db/`        | Database migrations (SQLite + MySQL)                |
| `docker/`    | Dockerfiles, nginx + certbot config                 |
| `docker-compose.yml` | The deployment: backend, frontend, nginx, certbot |
| `docs/`      | Setup & usage guides                                |

## License

MIT, as GoPhish and Gophish-NG. See `LICENSE` and `NOTICE.md`.
