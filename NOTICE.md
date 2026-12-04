# NOTICE

HookLine is a derivative work based on **[GoPhish](https://github.com/gophish/gophish)**
(Copyright © 2013 Jordan Wright), licensed under the MIT License. The original
license text is preserved in [LICENSE](LICENSE), as required; copyright lines
for the Gophish-NG portions and for the HookLine modifications were added
below the original one.

The project was originally scoped as a fork of "Anglerphish" (itself described
as a GoPhish fork adding AES-256-GCM field encryption and attachment-open
tracking). That project's source could not be located as a public repository,
so HookLine forks GoPhish directly and re-implements the described
capabilities as original work on top of it. Attachment-open tracking is
implemented with a linked picture, or a macro, in an uploaded Office file
that reads an address the phishing server answers per recipient; the old
binary Office formats and templates loaded from another address are refused
on upload (see docs/usage.md, *Attachments*). The other capabilities
(AES-256-GCM encryption at rest, multi-tenancy, and more) are implemented
as described.

## What changed from upstream GoPhish (0.12.1)

- Repository restructured: Go packages moved under `internal/`, entrypoint
  moved to `cmd/hookline/`. Legacy server-rendered admin UI (`static/`,
  `templates/`) relocated to `internal/webui/` — temporary, slated for
  removal once the new React frontend (`frontend/`) fully replaces it.
- Module renamed `github.com/gophish/gophish` → `github.com/hookline/hookline`
  (placeholder path; update when a permanent repository home is chosen).
- Binary renamed `gophish` → `hookline`.
- **Multi-tenancy added.** A new `Organization` model sits above `User`
  (`Organization → User`, and since 0.2.0 the organization directly owns
  its campaigns, groups, templates, pages and sending profiles). A new global `super_admin` role can manage every
  organization; the pre-existing `admin` role is now interpreted as
  org-scoped ("Org Admin") rather than instance-global. See
  `internal/models/organization.go`, `internal/models/rbac.go`, and
  `db/db_*/migrations/20261203000000_0.1.0_multi_tenant.sql`.
- Other HookLine-specific features (field encryption, attack template
  library, link-tracking, reporting/export, awareness module, Attack
  Playbook, React frontend, etc.) are tracked separately — see README.md.

## Code ported from Gophish-NG

HookLine takes over selected improvements from
**[Gophish-NG](https://github.com/raginx/gophish-ng)** (Copyright © 2026
Reinhard Westerholt (raginx)), another GoPhish fork licensed under the MIT
License.

- Reference commit: [`436e4b4`](https://github.com/raginx/gophish-ng/commit/436e4b4)
- Gophish-NG scopes data by team (`team_id`). HookLine scopes it by
  organization (`organization_id`), so every ported part is adapted to the
  organization model rather than copied unchanged.

Ported parts (this list grows with each upgrade phase):

- `internal/dialer`: the deny list used with `allowed_internal_hosts` no
  longer matches every IPv4 and IPv6 address.
- `internal/controllers/api/user.go`: a user cannot clear the lock or the
  forced password change on their own account.
- Database layer: the move from `jinzhu/gorm` to `gorm.io/gorm` and from
  `liamstask/goose` to `pressly/goose/v3` follows the Gophish-NG commits
  `014718d` and `498f19f`; the MySQL integration test is modelled on its
  `models/mysql_test.go`.
- Auditor role (`auditor`): a read-only role, here scoped to the
  organization. Completing a campaign, a `GET` upstream, is additionally
  guarded, and stored SMTP passwords are hidden from it.
- `internal/audit`: the JSON Lines audit log. HookLine adds the
  `organization_id` to every entry and its own events (organizations,
  Super Admin organization switch, PDF/Excel export).
- Unique names for templates, pages, sending profiles and groups, with a
  migration that renames existing duplicates. Gophish-NG makes them unique
  per user, HookLine per organization.
- Anonymous campaigns (`scrub_on_complete`, `scrubbed_date`) and automatic
  completion (`auto_complete_after_days`). HookLine keeps the position for
  its per-department statistics, also removes submitted form data from the
  encrypted event details, and leaves anonymized campaigns out of the
  per-person analytics.
- Sending profiles: send rate (`send_rate`) and CC (`cc`).
- Reporting mailbox: OAuth2 sign-in for Microsoft 365 and Google (XOAUTH2
  client, token refresh), login error counter with back-off, counter for
  reports outside of campaigns. HookLine stores secret and tokens with
  `internal/crypto` only, keeps the sign-in state on the server and has no
  custom provider.
- Tags (`tags`, `taggables`). Gophish-NG scopes them to a team or a user,
  HookLine to the organization; names are unique without regard to case.
- Content packs: export and import of templates and pages in the
  Gophish-NG format. HookLine adds the export of built-in library entries,
  limits on size and item count, and numbers imported names that are
  taken.
- NIST Phish Scale (`phish_scale`, `phish_scale_cues`): cue catalogue and
  rating per campaign. The trend across an organization's campaigns and
  its place in the PDF and Excel reports are HookLine's.
- CI layout: separate `gofmt`, `golangci-lint` and `govulncheck` jobs, and
  the `errcheck` exclusions in `.golangci.yml`.
