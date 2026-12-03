# HookLine

A modern, open-source **phishing simulation & security-awareness platform** — a fork of
[Anglerphish](https://infosecwriteups.com/) (itself a fork of
[GoPhish](https://github.com/gophish/gophish)).

> ⚠️ **Authorized use only.** HookLine is a defensive security-awareness training tool.
> Run simulations **only** against people and systems you are explicitly authorized to test.

## Features

- Multi-tenant: **Organizations → Users → Campaigns**, with isolated data per org
- AES-256-GCM encryption for sensitive fields at rest (inherited from Anglerphish)
- Modern **React + TypeScript + Tailwind** dashboard (replaces the legacy UI)
- Recharts-based campaign reporting dashboard (funnel, per-department stats, recipient drill-down, timeline)
- Pre-built attack-scenario template library (payroll, IT reset, CEO fraud, parcel, QRishing, generic harvester)
- Classical link-tracking (click/open/submit) for every template, including the payroll scenario — deliberately
  *not* attachment-based beaconing (e.g. the Excel remote-template open-detection technique), which was
  considered and rejected as unsafe for this platform
- Awareness module: "You were phished" landing pages + optional quiz + follow-up email
- In-app Attack Playbook (operator guidance)
- PDF + Excel report export
- One-command deploy: Docker Compose + Nginx + automatic TLS (Let's Encrypt)

## Quick start

```bash
cp .env.example .env         # then edit values (DOMAIN, admin creds, encryption key...)
cd docker
docker compose up -d
```

See [docs/setup.md](docs/setup.md) for the full setup guide and
[docs/usage.md](docs/usage.md) for operator usage.

## Repository layout

| Path         | Purpose                                             |
|--------------|-----------------------------------------------------|
| `cmd/`       | Go entrypoint(s)                                    |
| `internal/`  | Go backend logic (forked + extended)                |
| `frontend/`  | React app (Vite + Tailwind + TypeScript)            |
| `templates/` | Pre-built phishing email + landing-page templates   |
| `docker/`    | Dockerfiles, docker-compose, nginx + certbot config |
| `docs/`      | Setup & usage guides                                |

## License

Inherits GoPhish's license (MIT). See `LICENSE`.
