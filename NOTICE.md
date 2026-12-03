# NOTICE

HookLine is a derivative work based on **[GoPhish](https://github.com/gophish/gophish)**
(Copyright © 2013 Jordan Wright), licensed under the MIT License. The original
license text is preserved unmodified in [LICENSE](LICENSE), as required.

The project was originally scoped as a fork of "Anglerphish" (itself described
as a GoPhish fork adding AES-256-GCM field encryption and attachment-open
tracking). That project's source could not be located as a public repository,
so HookLine forks GoPhish directly and re-implements the described
capabilities as original work on top of it — with one deliberate deviation:
attachment-based open-detection (e.g. the Excel remote-template beaconing
technique) was evaluated and rejected as unsafe for this platform. HookLine
tracks opens/clicks/submissions via classical link-tracking instead (see
README.md). The other capabilities (AES-256-GCM encryption at rest,
multi-tenancy, and more) are implemented as described.

## What changed from upstream GoPhish (0.12.1)

- Repository restructured: Go packages moved under `internal/`, entrypoint
  moved to `cmd/hookline/`. Legacy server-rendered admin UI (`static/`,
  `templates/`) relocated to `internal/webui/` — temporary, slated for
  removal once the new React frontend (`frontend/`) fully replaces it.
- Module renamed `github.com/gophish/gophish` → `github.com/hookline/hookline`
  (placeholder path; update when a permanent repository home is chosen).
- Binary renamed `gophish` → `hookline`.
- **Multi-tenancy added.** A new `Organization` model sits above `User`
  (`Organization → User → Campaign/Group/Template/Page/SendingProfile`,
  the last five scoped transitively through their owning `User`, not
  directly). A new global `super_admin` role can manage every
  organization; the pre-existing `admin` role is now interpreted as
  org-scoped ("Org Admin") rather than instance-global. See
  `internal/models/organization.go`, `internal/models/rbac.go`, and
  `db/db_*/migrations/20261203000000_0.1.0_multi_tenant.sql`.
- Other HookLine-specific features (field encryption, attack template
  library, link-tracking, reporting/export, awareness module, Attack
  Playbook, React frontend, etc.) are tracked separately — see README.md.
