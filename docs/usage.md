# HookLine — Usage Guide

> ⚠️ Authorized security-awareness training only.

## Roles

An organization is a tenant (one company). Its campaigns, groups,
templates, landing pages and sending profiles belong to the organization
and are shared by all of its users; nothing is visible across
organizations. Four roles sit on top:

| Role (slug)                  | Scope                                                                                          |
|-------------------------------|-------------------------------------------------------------------------------------------------|
| Super Admin (`super_admin`)  | The root account. Creates/renames/deletes organizations, sees the overview of all of them, and can work inside any organization. |
| Org Admin (`admin`)          | Scoped to their own organization. Works with all of its objects and manages its users (but not a Super Admin, and cannot grant the Super Admin role). |
| User (`user`)                | Works with all objects of their own organization. |
| Auditor (`auditor`)          | Reads everything in their own organization (campaigns, results, reports, PDF/Excel exports, templates, groups) and changes nothing. |

The **Auditor** is meant for a customer contact, a works council or a data
protection officer. Every request that is not a read is refused with 403,
in the dashboard and with the auditor's API key alike; that includes
completing a campaign, sending test emails and imports. The only things an
auditor can change are their own password and API key. Stored SMTP
passwords are not shown to an auditor. The dashboard hides the buttons an
auditor cannot use.

A Super Admin chooses the organization to work in with the *Working in*
switcher of the dashboard, or over the API with the header
`X-Organization-Id: <id>`. The header is refused (403) for everyone else.
Deleting a user keeps the organization's objects; deleting an organization
deletes them.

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
  readable through the sending-profile endpoints of the organization that
  owns them.

- **Unique names.** The name of a template, landing page, sending profile
  or recipient group is unique within its organization (the same name may
  exist in another one). Saving a second object under a taken name is
  answered with `409 Conflict`. The upgrade to 0.3.0 renames existing
  duplicates by appending their id, e.g. `Payroll (17)`; the oldest one
  keeps its name and nothing is deleted.
- **Audit log.** Optional, see `docs/setup.md`.

Each user belongs to exactly one organization (`organization_id`), and so
does every campaign, group, template, page and sending profile. Upgrading
an existing database moves each object to the organization of the user who
created it.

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
