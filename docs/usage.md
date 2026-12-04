# HookLine — Usage Guide

> ⚠️ Authorized security-awareness training only.

## What's new in 0.3.0

- **Security keys (FIDO2/WebAuthn)** as second step of the sign-in, with
  several keys per account, a requirement per organization, reset by an
  administrator or on the command line, and clone detection. The dashboard
  signs in with a session of 12 hours instead of the permanent API key.
  See *Signing in with a security key*.
- **API keys can be disabled** per organization.
- **Auditor role**: a read-only login for an organization. See *Roles*.
- **Unique names** of templates, landing pages, sending profiles and
  recipient groups within an organization; existing duplicates are renamed
  to `Name (id)` by the upgrade.
- **Audit log** (optional): sign-ins, account and organization changes,
  campaign actions, exports and security-key events as JSON Lines, each
  with its organization. See `docs/setup.md`.
- **Anonymous campaigns** and **automatic completion** after a number of
  days. See *Anonymous campaigns*.
- **Send rate and CC** on sending profiles.
- **Reporting mailbox**: OAuth2 sign-in for Microsoft 365 and Google,
  visible login errors, counter for reports outside of campaigns.
- **Tags** on templates, pages, sending profiles, groups and campaigns.
- **Content packs**: export and import of templates and landing pages as
  one file.
- **NIST Phish Scale**: difficulty rating per campaign, trend on the
  dashboard and in the PDF/Excel reports.
- **Attachments**: upload files to an email in the editor (Excel, Word and
  PowerPoint with or without macros, PDF, images, text). A picture or macro
  linked to `…/track/attachment` records who opened the file ("Attachment
  Opened"). The old binary formats, programs and active content are
  refused. See *Attachments*.
- Under the hood: Go 1.26, `gorm.io/gorm`, `pressly/goose/v3`, updated
  dependencies, and CI jobs for `gofmt`, `golangci-lint` and
  `govulncheck`.

Upgrading from an earlier version: see *Upgrading an existing
installation* in `docs/setup.md`.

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
- **Security keys and sessions.** See the next section.

Each user belongs to exactly one organization (`organization_id`), and so
does every campaign, group, template, page and sending profile. Upgrading
an existing database moves each object to the organization of the user who
created it.

## Signing in with a security key (FIDO2/WebAuthn)

A security key is a second step after the password: a USB or NFC key, or a
passkey of the device (Windows Hello, Touch ID, a phone). It only works on
the real address of the dashboard, so a password typed into a look-alike
page is not enough to sign in. The server side is described in
`docs/setup.md` (HTTPS and a domain are required).

**Registering.** *Settings → Security → Add security key*, give it a name
and touch the key. An account can hold up to ten keys. Register a second
one and keep it somewhere safe: with a single key, losing it means waiting
for an administrator. From the first key on, the password alone no longer
signs the account in.

**Signing in.** After the password the browser asks for the key. The step
has to be finished within five minutes and its challenge is used once; a
sign-in that took too long starts again with the password. Attempts on the
second step are throttled like passwords. The PIN or fingerprint of the key
is asked for when the key supports it (user verification *preferred*); the
make of the key is not checked (attestation *none*).

**Who needs one.**

| Account                         | Key needed |
|---------------------------------|------------|
| Any account with a registered key | Always |
| Users of an organization with *Require a security key* | Always. Who has none registers one at the next sign-in, right after the password (and after choosing a new password, if that is due), and is only let in afterwards. Nobody is locked out by switching the policy on. |
| Super Admin                     | As soon as they have registered a key; the operator can make it mandatory from the start (`required_for_super_admin`, `docs/setup.md`). |

The policy is set per organization by its Org Admin, or by a Super Admin
working in it, under *Settings → Security*
(`PUT /api/organizations/me/security`). The last key of an account cannot
be deleted while one is required.

**Lost key.** An Org Admin resets the keys of a user of their own
organization, a Super Admin of anyone: *Users → Reset keys*
(`DELETE /api/users/{id}/webauthn`). All keys of the user are removed and
their sessions end; with the password they get in again and, if a key is
required, register a new one first. An Org Admin cannot reset a Super
Admin or a user of another organization. For the last Super Admin there is
`hookline reset-webauthn --user <name>` on the server.

**Cloned keys.** Keys count their uses. An answer whose counter is not
higher than the last one seen means there are two copies of the key: the
sign-in is refused and `webauthn_clone_detected` is written to the audit
log. Reset the keys of that account and register a new one. (Passkeys that
are synchronised between devices always report zero and are not affected.)

**Sessions.** The dashboard works with a session that ends at sign-out or
after 12 hours, not with the API key. A password set by an administrator
ends the sessions of that account, and so does a key reset.

**API keys.** An API key keeps working without a security key, because a
script cannot touch one. Treat it like a password that skips the second
step: give it only to scripts that need it, and reset it under *Settings →
Account* when in doubt. An organization that does not use the API should
switch it off with *Settings → Security → Disable API keys*: requests with
an API key of that organization are then refused with 403, new sign-ins no
longer return one, and the dashboard is not affected. Managing one's own
security keys needs a dashboard session; an API key cannot register,
rename or delete them.

**Audit log.** `login_success` carries the `method` (`password`,
`webauthn`, `webauthn_registration`); `login_failure` the reason
(`webauthn_failed`, `webauthn_challenge_invalid`,
`webauthn_clone_detected`, `webauthn_not_configured`). Further events:
`webauthn_credential_registered`, `webauthn_credential_renamed`,
`webauthn_credential_deleted`, `webauthn_reset`,
`webauthn_clone_detected`, `organization_security_changed` and `logout`.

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

### Completing a campaign

*Complete campaign* on the campaign page (`POST /api/campaigns/{id}/complete`)
ends a campaign: emails not sent yet are discarded and the links in sent
emails stop working. With **Complete automatically after** (API field
`auto_complete_after_days`, `0` = never) HookLine completes the campaign
itself that many days after its last email was due. The worker checks once
a minute; with the audit log enabled, the entry carries `"automatic":true`.

### Anonymous campaigns

Tick **Anonymous campaign** (API field `scrub_on_complete`) when only the
figures are needed. When such a campaign is completed, by hand or
automatically, its personal data is deleted for good:

- email address, first and last name, IP address and location of every
  recipient; the address becomes a pseudonym (`anonymized-<id>`)
- submitted form data and browser details in the timeline
- emails still waiting to be sent

Status, timestamps and **position** stay, so the funnel, the timeline and the
per-department statistics remain complete, in the dashboard and in the PDF
and Excel export. *Anonymize* on the page of any completed campaign
(`POST /api/campaigns/{id}/scrub`) does the same afterwards; a campaign that
is still running answers `409`. Neither can be undone, and a database backup
taken earlier still contains the data.

Keep in mind:

- In a very small department the kept position can still point to a
  person. Leave the position empty for such recipients, or do not report
  per department.
- Only the campaign is anonymized. The recipient groups keep their members.
- In the training plan (`GET /api/reports/analytics`) anonymized campaigns count
  in the totals and department figures, but not in the per-person list, the
  risk levels or the re-test dates; `anonymized_campaigns` says how many
  there are.

### Send rate and CC

A sending profile has two optional settings:

- **Send rate** (`send_rate`): the maximum number of emails per second for
  campaigns using this profile; `0` sends as fast as the server accepts.
  Use it when the mail server throttles or rejects bursts.
- **CC** (`cc`): comma-separated addresses that receive a copy of every
  campaign email. The copy is the recipient's own email, including their
  personal tracking link: a click from the CC address counts for that
  recipient. Use it for an archive mailbox, not for people who may click.

### Reporting mailbox

*Settings → Reporting mailbox* watches an IMAP mailbox that employees
forward suspicious mail to; a forwarded campaign email marks its recipient
as *reported*. The mailbox belongs to the login that configured it.

- **Sign-in**: password, or OAuth2 for Microsoft 365 and Google (see the
  [setup guide](setup.md#imap-with-oauth2-microsoft-365-google)).
- **Failed logins** are counted and shown with the last error. After each
  failure HookLine waits longer before the next attempt (1 s, 2 s, 4 s, …
  up to 30 minutes), so a wrong password does not lock the account. Saving
  the settings resets the count.
- **Reports outside of campaigns** are counted and shown. These emails may
  be real phishing; they stay in the mailbox for your security team.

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

## Attachments

An email template can carry files. Upload them in the email editor
(**Add file** under *Attachments*) or send them with the template in the
API (`attachments`: `name`, `type`, base64 `content`).

### What is accepted

| Type | Extensions | Refused when it contains |
|------|------------|--------------------------|
| Office without macros | `.xlsx` `.docx` `.pptx` | a macro project (`vbaProject.bin`), a macro-enabled content type, ActiveX controls, embedded OLE objects, a document template loaded from another address |
| Office with macros | `.xlsm` `.docm` `.pptm` `.xltm` `.dotm` `.potm` | a document template loaded from another address |
| PDF | `.pdf` | JavaScript, launch actions, embedded files, rich media |
| Images | `.png` `.jpg` `.jpeg` `.gif` | content that is not an image of that type |
| Text | `.txt` `.csv` `.ics` | anything that is not UTF-8 text |

Macros are allowed in the macro-enabled formats (`.xlsm`, `.docm`,
`.pptm` and their template variants), so a file whose macro reports the
open (see below) can be sent. A macro in a macro-free format (a `.xlsx`
that carries a `vbaProject.bin`, for instance) is still refused, because
the extension does not match the content. Whatever the format, a file that
loads a template from another address is refused: HookLine can neither
review nor personalise what that address serves.

Everything else is refused: the old binary Office formats
(`.xls`/`.doc`/`.ppt`, `.xlsb`, …), programs, scripts, archives and HTML
files. The limit is 10 MB per file. The checks run when a template is
saved (API: `400` with the reason) and in the editor as soon as a file is
added (`POST /api/attachments/inspect`). PDF checks look at the file as
stored; content hidden in compressed streams is not found, so treat them as
a safeguard, not a guarantee. Macros are not read: once a macro format is
allowed, the macro can do anything, so send only files you built or
reviewed yourself. Attachments saved before this version are not checked
again when a campaign sends them.

### Recording who opens an attachment

The phishing server answers `<campaign URL>/track/attachment?rid=<id>`
with a 1×1 picture and records the event **Attachment Opened** for that
recipient. Put that address into the file in one of two ways.

**A linked picture** (any Office format, no macros needed):

1. Insert → Pictures → This device; type the address, e.g.
   `https://portal.example.com/track/attachment`, into the file name field.
2. Choose **Link to File** (or **Insert and Link**) from the arrow next to
   *Insert*, so the picture is loaded from the address instead of embedded.
3. Make the picture tiny or move it out of sight, save and upload the file.

**A macro** (a macro-enabled format, `.xlsm`/`.docm`/`.pptm`): a macro that
runs on open and requests the address is more reliable than a picture,
because it does not depend on the picture being shown. Store the address in
a plain part of the file — a cell, a defined name or a document property —
and let the macro read it from there, **not** hardcoded in the macro code:
HookLine personalises and detects the address only where it sits in the
file's XML, and the compiled macro is a binary blob it does not touch. For
example, put `{{.AttachmentTrackingURL}}` (or any `…/track/attachment`
address) into a hidden cell `Z1`, then:

```vba
Private Sub Workbook_Open()
    Dim url As String, http As Object
    url = ThisWorkbook.Sheets(1).Range("Z1").Value
    Set http = CreateObject("MSXML2.XMLHTTP")
    http.Open "GET", url, False
    http.Send
End Sub
```

When the campaign sends, HookLine replaces every address in the file's XML
parts whose path ends in `/track/attachment` — whatever host or query it
has — with the recipient's own address. The variable
`{{.AttachmentTrackingURL}}` (also URL-encoded) works too, in Office files
and in `.txt`/`.csv`/`.ics` attachments. The editor says *tracking address
found* when the file has one, and *contains macros* for a macro file.
Opening the address without `rid` shows the picture and records nothing, so
building and testing the file is safe.

An opened attachment is shown beside the funnel like *reported*: the
result also moves to *Email Opened* if it was only *sent*; a click or a
submission stays the furthest step. Campaign summaries, position figures,
the recipient list, the timeline, the PDF/Excel reports and the
organization analytics (`attachment_opened`, `attachment_only`) carry it.
In the training plan an opened attachment counts as a failure, like a
click: medium risk at least, and it raises the department's failure rate.

**Limits.** Office loads external pictures and runs macros from an email
attachment only after the recipient leaves Protected View (**Enable
Editing**); a macro also needs macros to be enabled, which many
organisations switch off for files from the internet. Group policies or a
Trust Center setting can block external content or macros entirely. A
recorded open therefore means "opened, editing enabled, and — for a macro —
macros allowed"; no record does not prove the file stayed closed. Mail
gateways that detonate attachments in a sandbox can produce opens nobody
made — compare time and IP in the timeline. PDFs, images and text files do
not load the picture or run a macro. HookLine cannot check the behaviour of
every Office version and policy; test the file with your own client setup
before a campaign.

## Reporting

- Campaign dashboard: sent / opened / clicked / submitted / attachment
  opened / reported
- Per-user drill-down (who, when, IP, browser)
- Department/group statistics
- Export to PDF and Excel
- Timeline view

### NIST Phish Scale

A click rate only means something next to the difficulty of the email.
The [NIST Phish Scale](https://www.nist.gov/itl/applied-cybersecurity/phish-scale)
rates that difficulty from two inputs:

- **Cues**: how many signs the email contains that could give it away
  (errors, technical indicators, visual presentation, language and
  content, common tactics). 1–8 cues are "few", 9–14 "some", 15 or more
  "many".
- **Premise alignment**: how well the story fits the recipients' work and
  expectations: high, medium or low.

| Cues | High | Medium | Low |
|------|------|--------|-----|
| few  | very difficult | very difficult | moderately difficult |
| some | very difficult | moderately difficult | moderately to least difficult |
| many | moderately difficult | moderately difficult | least difficult |

Rate a campaign with **Rate this campaign** on its page (Org Admins and
users; auditors see the rating). The dashboard shows **Trend across
campaigns**: every campaign of the organization that has sent emails,
oldest first, with its difficulty and its click, submit and report rates
as a share of the emails sent. The PDF and Excel exports of a campaign
contain its rating and this trend. The rating holds no personal data and
stays when a campaign is anonymized; it is deleted with the campaign.

## Tags

Emails, landing pages, sending profiles, recipient groups and campaigns
can carry up to 20 tags of up to 64 characters each. Tags belong to an
organization and are never visible in another one. Their names are unique
without regard to case: "Finance" and "finance" are the same tag.

- Type tags into the **Tags** field of an editor; unknown ones are
  created. A campaign's tags are edited on its page.
- Every list has a tag filter. With several tags selected, an entry is
  shown if it carries at least one of them. The API takes `?tag=name` (repeatable) on the list
  endpoints.
- **Settings → Tags** renames a tag, sets its colour, shows how often it
  is used and deletes it. Deleting a tag removes it from all objects; the
  objects stay.
- An API request that leaves out `tags` keeps the tags of the object; an
  empty list removes them.

## Content packs

A content pack is a JSON file with email templates and landing pages. It
moves content between organizations and between HookLine instances, e.g.
from an online staging system to the offline one.

- **Export**: under *Emails* and *Landing pages*, export everything or
  tick entries and export the selection. A built-in library entry is
  exported from its preview dialog and produces the email and, if it has
  one, its landing page. Auditors may export.
- **Import**: *Import content pack* adds the entries to the current
  organization. Nothing is overwritten: an entry whose name is taken is
  imported as "Name (2)", "Name (3)" and so on, and the result lists
  every rename. An entry that fails validation is skipped and reported;
  the rest is imported.
- A pack carries names, subjects, bodies, envelope senders, attachments,
  page settings and tags, but no ids, owners, recipients, sending
  profiles or results. Tags are created in the importing organization
  where they do not exist.
- Limits: 32 MB per file, 200 templates and 200 pages per pack.
- The format (`format_version` "1") matches the content packs of
  Gophish-NG, so packs can be exchanged with it.
- With the audit log enabled, exports and imports are recorded
  (`content_pack_exported`, `content_pack_imported`).

A pack is as sensitive as the templates in it. Only import packs from a
source you trust: a landing page is HTML that is later served to your
recipients.

## Awareness module

Configure per template: the "You were phished" landing page, red-flag explanations,
an optional 1–3 question quiz, and an optional follow-up awareness email.

## Attack Playbook

In-app operator guidance: target research, per-department pretexts, high-open subject
lines/sender names, and OPSEC tips. Educational content for authorized operators.
