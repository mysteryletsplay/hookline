# HookLine — Usage Guide

> ⚠️ Authorized security-awareness training only.

## Roles

HookLine layers three roles on top of its multi-tenant hierarchy
(`Organization → User → Campaign/Group/Template/Page/Sending Profile`):

| Role (slug)                  | Scope                                                                                          |
|-------------------------------|-------------------------------------------------------------------------------------------------|
| Super Admin (`super_admin`)  | Global. Can create/rename/delete any organization, and do everything an Org Admin can do, in any organization. |
| Org Admin (`admin`)          | Scoped to their own organization. Can manage every user, campaign, group, template, page, and sending profile belonging to other users *within that organization* — not other organizations. |
| User (`user`)                | Can create, manage, and view their own objects and campaigns only (unchanged from upstream GoPhish). |

The very first account created on a fresh install (`admin` / bootstrap
password from the log, or `HOOKLINE_INITIAL_ADMIN_PASSWORD`) is a **Super
Admin** in the **Default Organization**. Use `POST /api/organizations`
(Super Admin only) to create additional organizations, then create an Org
Admin user inside each one.

Each user belongs to exactly one organization (`organization_id`); a
campaign/group/template/page/sending-profile is scoped transitively through
its owning user, not tagged with an organization id of its own.

## Running a campaign

There is no dedicated campaign-creation wizard in the React dashboard yet —
campaigns, groups, templates, pages, and sending profiles are created
through the API (`POST /api/groups/`, `/api/templates/`, `/api/pages/`,
`/api/smtp/`, `/api/campaigns/`). The steps are the same ones GoPhish has
always used:

1. **Targets** — create a group with a target list (`first_name`, `last_name`,
   `email`, `position`)
2. **Template** — import one from the attack template library (below) or
   author your own
3. **Sending profile** — configure the SMTP sender
4. **Campaign** — tie a template, page, group, and sending profile together,
   with an immediate or scheduled launch date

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

Browse them under **Template Library** in the dashboard, or via
`GET /api/library/`; import one with `POST /api/library/{key}/import`, which
copies it into your own editable Template (and Page, if it has one) — from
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
