import { Link } from "react-router-dom";
import { PageHeader } from "../components/ui";
import {
  Code,
  CodeBlock,
  DocLayout,
  DocSection,
  ExternalDoc,
} from "../components/docs";

const toc = [
  { id: "auth", label: "Authentication" },
  { id: "endpoints", label: "Endpoints" },
  { id: "example", label: "Example" },
  { id: "gophish", label: "GoPhish API reference" },
];

const base = `${window.location.origin}/api`;

const groups: {
  title: string;
  note?: string;
  rows: [string, string, string][];
}[] = [
  {
    title: "Campaigns",
    rows: [
      ["GET, POST", "/campaigns/", "List campaigns; create and launch one"],
      ["GET", "/campaigns/summary", "All campaigns with their counters"],
      [
        "GET, DELETE",
        "/campaigns/{id}",
        "One campaign with results and timeline",
      ],
      ["GET", "/campaigns/{id}/results", "Results and timeline only"],
      ["GET", "/campaigns/{id}/summary", "Counters only"],
      ["GET", "/campaigns/{id}/positions", "Counters per position"],
      [
        "GET, POST",
        "/campaigns/{id}/complete",
        "Mark the campaign as completed; an anonymous campaign is anonymized",
      ],
      [
        "POST",
        "/campaigns/{id}/scrub",
        "Delete the personal data of a completed campaign for good; the figures stay",
      ],
      ["GET", "/campaigns/{id}/export.pdf · export.xlsx", "Report download"],
      [
        "PUT",
        "/campaigns/{id}/tags",
        'Replace the tags of a campaign: {"tags": ["…"]} — HookLine only',
      ],
      [
        "GET, PUT",
        "/campaigns/{id}/phishscale",
        "NIST Phish Scale rating: premise_alignment (high, medium, low), cues {key: count}, notes",
      ],
      [
        "GET",
        "/reports/phish-scale",
        "Difficulty and click, submit and report rates of every campaign, oldest first",
      ],
      [
        "GET",
        "/reports/recipient-history?email=",
        "One recipient across all campaigns",
      ],
      [
        "GET",
        "/reports/analytics",
        "Outcomes, departments, risk and training suggestions — HookLine only",
      ],
    ],
  },
  {
    title: "Building blocks",
    rows: [
      ["GET, POST", "/groups/", "Recipient groups"],
      ["GET, PUT, DELETE", "/groups/{id}", "One group with its recipients"],
      ["GET, POST", "/templates/", "Email templates"],
      [
        "GET, PUT, DELETE",
        "/templates/{id}",
        "One email template; the old binary Office formats, programs and active content as attachments are refused with 400",
      ],
      [
        "POST",
        "/attachments/inspect",
        "Check a file ({name, type, content in base64}) against the attachment rules and look for the tracking address — HookLine only",
      ],
      ["GET, POST", "/pages/", "Landing pages"],
      ["GET, PUT, DELETE", "/pages/{id}", "One landing page"],
      ["GET, POST", "/smtp/", "Sending profiles"],
      ["GET, PUT, DELETE", "/smtp/{id}", "One sending profile"],
      [
        "POST",
        "/util/send_test_email",
        "Send a test email through a sending profile",
      ],
      [
        "POST",
        "/import/group · /import/email · /import/site",
        "Import recipients (CSV), an email, or clone a site",
      ],
    ],
  },
  {
    title: "Built-in templates",
    note: "HookLine only.",
    rows: [
      ["GET", "/library/", "All built-in emails with their landing pages"],
      ["GET", "/library/{key}", "One of them"],
      [
        "POST",
        "/library/{key}/import",
        "Copy it into your own email and landing page; ?part=email or ?part=page copies one of them",
      ],
    ],
  },
  {
    title: "Administration",
    rows: [
      ["GET, POST", "/users/", "Users (Org Admin and above)"],
      [
        "GET, PUT, DELETE",
        "/users/{id}",
        "One user; every account may read and change itself",
      ],
      [
        "GET, POST",
        "/organizations/",
        "Organizations (Super Admin) — HookLine only",
      ],
      [
        "GET, PUT, DELETE",
        "/organizations/{id}",
        "One organization (Super Admin) — HookLine only",
      ],
      [
        "GET",
        "/organizations/me",
        "The organization the request works in — HookLine only",
      ],
      [
        "GET",
        "/organizations/overview",
        "Key figures of every organization (Super Admin) — HookLine only",
      ],
      ["GET, POST", "/webhooks/", "Webhooks (Super Admin)"],
      [
        "GET, PUT, DELETE",
        "/webhooks/{id}",
        "One webhook; POST …/validate sends a test event",
      ],
      [
        "GET, POST",
        "/imap/",
        "Reporting mailbox; POST /imap/validate tests the login",
      ],
      [
        "POST",
        "/imap/oauth/authorize",
        "Start the OAuth2 sign-in of the saved mailbox: answers with the URL to open",
      ],
      [
        "POST",
        "/imap/oauth/disconnect",
        "Delete the stored OAuth2 tokens of the mailbox",
      ],
      [
        "GET, POST",
        "/tags/",
        "Tags of the organization with how often each is used; create one",
      ],
      [
        "GET, PUT, DELETE",
        "/tags/{id}",
        "One tag: rename, colour (#rrggbb), delete",
      ],
      [
        "GET",
        "/content-packs/export?templates=&pages=&library=",
        "Download a content pack: ids separated by commas or “all”; library takes keys of built-in entries",
      ],
      [
        "POST",
        "/content-packs/import",
        "Import a content pack (JSON body); answers with the counts and every rename",
      ],
      ["POST", "/reset", "Replace the caller’s API key"],
    ],
  },
  {
    title: "Sign-in and security keys",
    note: "HookLine only.",
    rows: [
      [
        "POST",
        "/login",
        "Username and password. 200 with token and api_key, or 202 with login_token and webauthn when a security key is needed",
      ],
      [
        "POST",
        "/login/webauthn",
        "Second step: {login_token, credential} (and name when registering). Answers like a completed /login",
      ],
      ["POST", "/logout", "End the session the request was made with"],
      [
        "GET",
        "/webauthn/credentials",
        "The caller’s security keys and whether one is required",
      ],
      [
        "PUT, DELETE",
        "/webauthn/credentials/{id}",
        "Rename or delete one of the caller’s keys — session only, not with an API key",
      ],
      [
        "POST",
        "/webauthn/register/begin · /finish",
        "Add a key to the caller’s account — session only",
      ],
      [
        "DELETE",
        "/users/{id}/webauthn",
        "Remove all security keys of a user and end their sessions (Org Admin: own organization)",
      ],
      [
        "GET, PUT",
        "/organizations/me/security",
        "Sign-in policy of the organization: require_fido2, api_keys_disabled (Org Admin and above)",
      ],
    ],
  },
];

export default function ApiDocs() {
  return (
    <div className="space-y-8">
      <PageHeader
        title="API Documentation"
        description="Everything the dashboard does goes through this REST API; scripts can use it the same way."
      />
      <DocLayout toc={toc}>
        <DocSection id="auth" title="Authentication">
          <p>
            The API of this instance is at <Code>{base}</Code>. Every request
            carries your API key, either as a header or as the{" "}
            <Code>api_key</Code> query parameter:
          </p>
          <CodeBlock>{`Authorization: Bearer <your API key>`}</CodeBlock>
          <p>
            You get a key in exchange for a username and password. The key is
            the same until it is reset under{" "}
            <Link to="/settings?tab=account">Settings → Account</Link>.
          </p>
          <p>
            Every request works in the organization of the account. A Super
            Admin can work inside another organization by naming it; anyone else
            sending a foreign id gets <Code>403</Code>:
          </p>
          <CodeBlock>{`X-Organization-Id: <organization id>`}</CodeBlock>
          <CodeBlock>{`POST ${base}/login
Content-Type: application/json

{"username": "…", "password": "…"}`}</CodeBlock>
          <p>
            The answer also carries a <Code>token</Code>: a session that is sent
            the same way as an API key, ends after 12 hours or with{" "}
            <Code>POST /logout</Code>, and is what the dashboard uses. An
            account that needs a security key gets <Code>202</Code> with a{" "}
            <Code>login_token</Code> and WebAuthn options instead; a browser
            answers them at <Code>/login/webauthn</Code> within five minutes. A
            script cannot do that step: it uses the API key, which works without
            a security key unless the organization has disabled API keys (then{" "}
            <Code>403</Code>).
          </p>
          <p>
            An account with a temporary password is answered with{" "}
            <Code>password_change_required: true</Code> and gets its key only
            when the request also carries <Code>new_password</Code>. Requests
            and responses are JSON; errors come as{" "}
            <Code>{`{"success": false, "message": "…"}`}</Code> with a matching
            HTTP status.
          </p>
        </DocSection>

        <DocSection id="endpoints" title="Endpoints">
          <p>
            Paths are relative to the API address above. Collection paths end
            with a slash.
          </p>
          {groups.map((g) => (
            <div key={g.title} className="space-y-2">
              <h3 className="pt-2 font-medium text-slate-100">
                {g.title}{" "}
                {g.note && (
                  <span className="ml-1 text-xs font-normal text-slate-500">
                    {g.note}
                  </span>
                )}
              </h3>
              <div className="overflow-x-auto rounded-md border border-slate-800">
                <table className="w-full text-left text-sm">
                  <tbody className="divide-y divide-slate-800">
                    {g.rows.map(([method, path, what]) => (
                      <tr key={path}>
                        <td className="w-36 px-3 py-2 font-mono text-[11px] text-indigo-300">
                          {method}
                        </td>
                        <td className="px-3 py-2 font-mono text-xs text-slate-100">
                          {path}
                        </td>
                        <td className="px-3 py-2 text-slate-400">{what}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          ))}
        </DocSection>

        <DocSection id="example" title="Example: create a campaign">
          <p>
            A campaign names its template, landing page, sending profile and
            groups; they are looked up among your own objects. Without{" "}
            <Code>launch_date</Code> it starts immediately.
          </p>
          <CodeBlock>{`curl -X POST ${base}/campaigns/ \\
  -H "Authorization: Bearer $HOOKLINE_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "Q1 payroll simulation",
    "template": {"name": "Gehaltsabrechnung (DE)"},
    "page": {"name": "Gehaltsabrechnung (DE)"},
    "smtp": {"name": "Awareness mail server"},
    "url": "${window.location.origin}/landing",
    "launch_date": "2027-01-15T08:00:00Z",
    "groups": [{"name": "Buchhaltung"}]
  }'`}</CodeBlock>
        </DocSection>

        <DocSection id="gophish" title="GoPhish API reference">
          <p>
            The request and response bodies of campaigns, groups, templates,
            pages and sending profiles are those of GoPhish, whose reference
            documents every field. It is on the internet and will not open on an
            instance without access to it.
          </p>
          <ExternalDoc
            href="https://docs.getgophish.com/api-documentation/"
            title="GoPhish API Documentation"
            text="Field-by-field reference for the endpoints HookLine inherits."
          />
        </DocSection>
      </DocLayout>
    </div>
  );
}
