# HookLine — Usage Guide

> ⚠️ Authorized security-awareness training only.

## Roles

HookLine layers three roles on top of its multi-tenant hierarchy
(`Organization → User → Campaign/Group/Template/Page/Sending Profile`):

| Role (slug)                  | Scope                                                                                          |
|-------------------------------|-------------------------------------------------------------------------------------------------|
| Super Admin (`super_admin`)  | Global. Can create/rename/delete any organization, and do everything an Org Admin can do, in any organization. |
| Org Admin (`admin`)          | Scoped to their own organization. Can manage its users (but not a Super Admin, and cannot grant the Super Admin role) and can view, export, complete and delete every campaign run by its members — never those of other organizations. Groups, templates, pages and sending profiles stay private to the user who created them. |
| User (`user`)                | Can create, manage, and view their own objects and campaigns only (unchanged from upstream GoPhish). |

The very first account created on a fresh install (`admin` / bootstrap
password from the log, or `HOOKLINE_INITIAL_ADMIN_PASSWORD`) is a **Super
Admin** in the **Default Organization**. Use `POST /api/organizations`
(Super Admin only) to create additional organizations, then create an Org
Admin user inside each one.

A few things are deliberately stricter than upstream GoPhish:

- **First sign-in.** The bootstrap password is temporary. The first login
  (dashboard or `POST /api/login`) is only accepted together with a new
  password; the dashboard asks for it automatically.
- **Login throttling.** Repeated attempts on one username are limited to
  about five per minute.
- **API keys.** A user's API key is only ever returned to that user. An
  administrator listing or editing other accounts sees an empty `api_key`.
  Locking an account also disables its API key.
- **Webhooks** are instance-wide (they receive the events of every
  organization), so only a Super Admin can manage them.
- **SMTP passwords** are not included in campaign responses; they are only
  readable through the sending-profile endpoints of the user who owns them.

Each user belongs to exactly one organization (`organization_id`); a
campaign/group/template/page/sending-profile is scoped transitively through
its owning user, not tagged with an organization id of its own.

## Running a campaign

Everything a campaign needs is set up in the dashboard (the same steps are
available through the API, see **API Documentation** in the sidebar):

1. **Sending profile** — *Settings → Sending profiles*: the SMTP server and
   sender address. *Send test* checks that mail really leaves the server.
2. **Recipients** — *Recipients*: a group with a target list (`first_name`,
   `last_name`, `email`, `position`), typed in, pasted, or imported from CSV.
3. **Email and landing page** — *Emails* and *Landing pages*: each has
   *Built-in templates* (add as is, or customize first) and *Created by you*
   (write your own, edit, delete).
4. **Campaign** — *Campaigns → New campaign*: ties a template, page, groups
   and sending profile together, with an immediate or scheduled launch.

The dashboard's **User Guide** page covers the same steps for operators, and
lists what changed in each update.

With the Docker deployment, set the campaign's **URL** to
`https://<DOMAIN>/landing`. nginx only forwards `/landing`, `/track` and
`/report` to the phishing server (everything else on the domain is the
dashboard), and it serves those paths with a sandboxing
`Content-Security-Policy`, so a landing page's scripts cannot read the
dashboard's session even though both share the domain.

Once launched, progress and results are viewable in the dashboard
(`Campaigns` → a campaign's detail page).

## Attack template library

Eight ready-made pretexts ship with HookLine, each with a German-language
email (and, where noted, a matching landing page), operator guidance (see
Attack Playbook, below), and awareness content for the post-click reveal:

| Key                           | Scenario                                              | Landing page |
|--------------------------------|--------------------------------------------------------|:---:|
| `payroll_de`                   | Gehaltsabrechnung (HR/payroll notification)             | Yes |
| `it_support_reset`             | IT-Support password reset                               | Yes |
| `ceo_fraud`                    | CEO fraud / spear phishing (email-only)                 | No  |
| `parcel_notification`          | Parcel/delivery notification                             | Yes |
| `qrishing`                     | QR-code phishing (scanned document)                      | Yes |
| `credential_harvester_m365`    | Generic credential harvester, Microsoft 365 styling      | Yes |
| `credential_harvester_google`  | Generic credential harvester, Google Workspace styling   | Yes |
| `credential_harvester_vpn`     | Generic credential harvester, VPN/remote-access styling  | Yes |

Browse them under **Emails** and **Landing pages** in the dashboard, or via
`GET /api/library/`; import one with `POST /api/library/{key}/import`, which
copies it into your own editable Template (and Page, if it has one;
`?part=email` or `?part=page` copies only that half) — from
then on it behaves like any template you wrote yourself.

## Reporting

- Campaign dashboard: sent / opened / clicked / submitted / reported
- Per-user drill-down (who, when, IP, browser)
- Department/group statistics
- Export to PDF and Excel
- Timeline view

## Awareness module

Configure per template: the "You were phished" landing page, red-flag explanations,
an optional 1–3 question quiz, and an optional follow-up awareness email.

## Attack Playbook

In-app operator guidance: target research, per-department pretexts, high-open subject
lines/sender names, and OPSEC tips. Educational content for authorized operators.
