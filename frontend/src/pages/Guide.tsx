import { Link } from "react-router-dom";
import { PageHeader } from "../components/ui";
import { Code, DocLayout, DocSection, ExternalDoc } from "../components/docs";

const toc = [
  { id: "first-campaign", label: "Your first campaign" },
  { id: "results", label: "Reading the results" },
  { id: "attachments", label: "Attachments" },
  { id: "tags", label: "Tags and content packs" },
  { id: "training", label: "Risk and training plan" },
  { id: "roles", label: "Roles and organizations" },
  { id: "security-keys", label: "Security keys" },
  { id: "differences", label: "HookLine vs. GoPhish" },
  { id: "whats-new", label: "What's new" },
  { id: "gophish", label: "GoPhish documentation" },
];

// Newest first. Add an entry whenever the dashboard gains something an
// operator would notice.
const updates: { version: string; items: string[] }[] = [
  {
    version: "Version 0.3.0",
    items: [
      "Security keys (FIDO2/WebAuthn): register a USB or NFC key or a passkey under Settings → Security and it is asked for after the password at every sign-in. An organization can require one for all of its users; who has none registers one at the next sign-in.",
      "Org Admins can reset the security keys of a user who lost theirs (Users → Reset keys), and switch off API keys for their organization.",
      "The dashboard signs in with a session that ends at sign-out or after 12 hours instead of the permanent API key.",
      "New Auditor role: a read-only login for an organization, for example for a customer, a works council or a data protection officer.",
      "Names of emails, landing pages, sending profiles and recipient groups are unique within an organization. Existing duplicates were renamed by appending their number, e.g. “Payroll (17)”.",
      "Anonymous campaigns: tick “Anonymous campaign” when creating one, and its names, addresses, IP addresses and submitted data are deleted for good once it is completed. The figures, also per department, stay. A completed campaign can be anonymized afterwards from its page.",
      "A campaign can complete itself a set number of days after its last email was due.",
      "Sending profiles have a send rate (emails per second) and a CC field.",
      "The reporting mailbox can sign in with OAuth2 at Microsoft 365 and Google, shows failed logins, and counts reported emails that belong to no campaign.",
      "Tags: label emails, landing pages, sending profiles, recipient groups and campaigns, and filter every list by them. Tags belong to the organization; rename, colour or delete them under Settings → Tags.",
      "Content packs: export emails and landing pages, your own or from the built-in library, as one JSON file and import it into another organization or another HookLine. A name that is already taken gets a number, e.g. “Payroll (2)”.",
      "NIST Phish Scale: rate on the campaign page how hard its email is to recognise. The dashboard shows the difficulty next to the click, submit and report rates of all campaigns, and the PDF and Excel reports contain both.",
      "Attachments: add a file to an email in the editor. Excel, Word and PowerPoint files with or without macros, PDFs, images and text are accepted; the old binary formats, programs and active content are refused. A picture or a macro in an Office file linked to …/track/attachment reports who opened the file, shown as “Attachment opened” in the campaign, the reports and the training plan.",
      "Optional audit log on the server: sign-ins, changes to users and organizations, campaign launches and deletions, exports and a Super Admin entering an organization are written to a file, each with the organization concerned.",
    ],
  },
  {
    version: "December 2026",
    items: [
      "Organizations now own their data: recipients, emails, landing pages, sending profiles and campaigns are shared inside a company and separated between companies.",
      "Root view for the Super Admin: overview of all organizations, and a switcher to work inside any one of them.",
      "Pie charts on the dashboard and on each campaign: what recipients did, how many reported.",
      "Training plan: most susceptible departments, risk per person, suggested training and re-test dates, CSV export.",
      "Emails and landing pages are separate sections, each with built-in templates and those created by you.",
      "Emails and landing pages can be written, customized from a template and edited in the dashboard, with a live preview.",
      "Campaigns can be created, scheduled and deleted in the dashboard.",
      "New Recipients page: groups with manual entry, pasted lists and CSV import.",
      "New Settings page: sending profiles with test email, reporting mailbox (IMAP), webhooks, password and API key.",
      "Users can be added, edited, locked and deleted; organizations renamed and deleted.",
      "Account menu in the sidebar for switching accounts and signing out.",
      "This User Guide and the API Documentation.",
      "Faster first load, database indexes and updated backend dependencies.",
    ],
  },
];

export default function Guide() {
  return (
    <div className="space-y-8">
      <PageHeader
        title="User Guide"
        description="How to run a phishing simulation with HookLine. For authorized security-awareness training only."
      />
      <DocLayout toc={toc}>
        <DocSection id="first-campaign" title="Your first campaign">
          <p>
            A campaign is assembled from four building blocks. Set them up in
            this order, then create the campaign:
          </p>
          <ol className="list-decimal space-y-2.5 pl-5">
            <li>
              <strong>Sending profile.</strong> Under{" "}
              <Link to="/settings">Settings → Sending profiles</Link>, enter the
              SMTP server and the sender address. Use <em>Send test</em> to
              check that mail really leaves the server before you rely on it. If
              the server limits how fast it accepts mail, set a{" "}
              <em>send rate</em>.
            </li>
            <li>
              <strong>Recipients.</strong> Under{" "}
              <Link to="/recipients">Recipients</Link>, create a group and add
              people by hand, by pasting a list, or from a CSV file with the
              columns first name, last name, email, position.
            </li>
            <li>
              <strong>Email.</strong> Under <Link to="/emails">Emails</Link>,
              the tab <em>Built-in templates</em> holds ready-made emails: open
              one, look at the preview and choose <em>Add to my emails</em>, or{" "}
              <em>Customize first</em> to change it before saving.{" "}
              <em>Create email</em> starts from an empty one. What you added or
              wrote is under <em>Created by you</em> and can be edited there.
            </li>
            <li>
              <strong>Landing page.</strong>{" "}
              <Link to="/landing-pages">Landing pages</Link> works the same way:
              take a built-in page, customize one, or create your own. Adding a
              built-in email can add its matching landing page in the same step.
            </li>
            <li>
              <strong>Campaign.</strong> Under{" "}
              <Link to="/campaigns?new=1">Campaigns → New campaign</Link>, pick
              the template, landing page, sending profile and groups. Leave{" "}
              <em>Launch</em> empty to send at once, or set a time to schedule
              it.
            </li>
          </ol>
          <p>
            The <strong>phishing URL</strong> of a campaign is the address
            recipients reach when they click. With the Docker deployment it must
            be <Code>https://&lt;your domain&gt;/landing</Code>; only{" "}
            <Code>/landing</Code>, <Code>/track</Code> and <Code>/report</Code>{" "}
            are routed to the phishing server.
          </p>
        </DocSection>

        <DocSection id="results" title="Reading the results">
          <p>
            Open a campaign to see its funnel:{" "}
            <strong>sent → opened → clicked → submitted</strong>, plus how many
            recipients <strong>reported</strong> the email. Below it are the
            figures per position, every recipient with their current status, and
            the timeline of events.
          </p>
          <p>
            &ldquo;Opened&rdquo; relies on a tracking image, which many mail
            clients block; treat it as a lower bound. Clicks and submissions are
            exact. Results can be exported as PDF or Excel from the campaign
            page.
          </p>
          <p>
            To count reports, set up the{" "}
            <Link to="/settings?tab=mailbox">reporting mailbox</Link>: employees
            forward suspicious mail to it, and HookLine marks the matching
            recipient as having reported. Microsoft 365 and Google no longer
            accept a password for IMAP; choose <em>OAuth2</em> as sign-in, enter
            the client ID and secret of an app registration and use{" "}
            <em>Save and connect account</em>. This needs an encryption key on
            the server, and the server must reach the provider on the internet.
            If the login keeps failing, the page says so and HookLine retries
            less and less often, at most every 30 minutes.
          </p>
          <p>
            <strong>Completing.</strong> <em>Complete campaign</em> on the
            campaign page ends it: unsent emails are discarded and the links
            stop working. With <em>Complete automatically after</em> set when
            creating the campaign, HookLine does this itself that many days
            after the last email was due.
          </p>
          <p>
            <strong>Anonymous campaigns.</strong> If you only need figures, tick{" "}
            <em>Anonymous campaign</em>. When the campaign is completed, the
            names, email addresses, IP addresses, locations and submitted data
            of its recipients are deleted and cannot be restored; recipients
            remain as numbered pseudonyms with their status and position, so the
            funnel and the department breakdown stay complete.{" "}
            <em>Anonymize</em> does the same later for any completed campaign.
            Two things to keep in mind: in a very small department a result may
            still point to a person, and the recipient groups themselves are not
            touched. In the training plan, anonymized campaigns count in the
            totals and department figures, not per person.
          </p>
          <p>
            <strong>Detection difficulty (NIST Phish Scale).</strong> A click
            rate says little without knowing how hard the email was. On the
            campaign page, <em>Rate this campaign</em> asks for two things: how
            many cues the email contains that could give it away (spelling
            mistakes, a sender address that does not fit, a generic greeting,
            time pressure and so on), and how well its story fits the
            recipients&apos; work (premise alignment). Few cues and a fitting
            story make a <em>very difficult</em> email, many cues and an
            unrelated story a <em>least difficult</em> one. The dashboard lists
            all campaigns from oldest to newest with their difficulty and rates:
            a falling click rate only shows progress if the emails did not get
            easier. Rating and trend are part of the PDF and Excel reports, and
            the rating stays when a campaign is anonymized.
          </p>
        </DocSection>

        <DocSection id="attachments" title="Attachments">
          <p>
            An email can carry files. In the email editor, <em>Add file</em>{" "}
            under <em>Attachments</em> uploads one; HookLine checks it straight
            away and says why if it refuses it. Accepted are Excel, Word and
            PowerPoint files with or without macros (.xlsx/.xlsm, .docx/.docm,
            .pptx/.pptm and the template variants), PDFs, images (.png, .jpg,
            .gif) and text (.txt, .csv, .ics), up to 10 MB each. Refused are the
            old binary formats (.xls, .doc, .ppt), a macro inside a macro-free
            format (an .xlsx that carries a macro project), a link to a document
            template elsewhere, PDFs with scripts or embedded files, and
            programs, scripts, archives and HTML files. A macro can do anything
            once enabled, so send only files you built or reviewed yourself.
          </p>
          <p>
            <strong>Seeing who opens the file.</strong> Put the address of the
            tracking picture — your campaign URL followed by{" "}
            <code>/track/attachment</code>, e.g.{" "}
            <code>https://portal.example.com/track/attachment</code> — into the
            file. Any address ending in <code>/track/attachment</code> will do,
            since HookLine replaces it with each recipient&apos;s own address
            when it sends. Two ways:
          </p>
          <ul className="list-disc space-y-1.5 pl-5">
            <li>
              <strong>A linked picture</strong> (any format, no macros):{" "}
              <em>Insert → Pictures → This device</em>, type the address into
              the file name field and choose <em>Link to File</em> from the
              arrow next to <em>Insert</em>, so the picture is loaded from the
              address instead of embedded. Make it small or place it out of
              sight.
            </li>
            <li>
              <strong>A macro</strong> (a macro file, .xlsm/.docm/.pptm): a
              macro that runs on open and requests the address is more reliable,
              because it does not depend on the picture being shown. Store the
              address in a cell, a defined name or a document property and let
              the macro read it from there — not hardcoded in the macro, which
              HookLine cannot personalise. The usage guide has a ready-to-paste
              example.
            </li>
          </ul>
          <p>
            The editor shows <em>tracking address found</em> once the file has
            one, and <em>contains macros</em> for a macro file. When the
            recipient opens the file, Office loads the picture or runs the
            macro, and the campaign records <em>Attachment Opened</em>: a column
            in the recipient list, a figure in the funnel and the reports, and a
            failure in the training plan, like a click.
          </p>
          <p>
            <strong>What it can and cannot tell.</strong> Office loads linked
            pictures and runs macros from an email attachment only after the
            recipient leaves Protected View with <em>Enable Editing</em>; a
            macro also needs macros to be allowed, which many organizations
            switch off. A recorded open therefore means the file was opened and
            editing (and, for a macro, macros) enabled; no record does not mean
            the file stayed closed. Mail gateways that open attachments in a
            sandbox can cause an open nobody made; check the time and the IP
            address in the timeline if one looks odd. PDFs, images and text
            files cannot report an open. Opening the address without a recipient
            (e.g. while you build the file) shows the picture and records
            nothing.
          </p>
        </DocSection>

        <DocSection id="tags" title="Tags and content packs">
          <p>
            <strong>Tags.</strong> Emails, landing pages, sending profiles,
            recipient groups and campaigns can carry up to 20 tags, e.g.{" "}
            <em>finance</em>, <em>Q3</em> or a customer name. Type them into the{" "}
            <em>Tags</em> field of the editor; a tag that does not exist yet is
            created. Every list has a tag filter above it. Tags belong to your
            organization and nobody else sees them. Upper and lower case make no
            difference: “Finance” and “finance” are the same tag. Under{" "}
            <em>Settings → Tags</em> you rename a tag, give it a colour, see how
            often it is used, or delete it, which removes it from everything it
            was on.
          </p>
          <p>
            <strong>Content packs.</strong> A content pack is one JSON file with
            emails and landing pages. Under <em>Emails</em> and{" "}
            <em>Landing pages</em>, export everything or tick single entries; a
            built-in library entry is exported from its preview.{" "}
            <em>Import content pack</em> adds the contents of a file to your
            organization. Nothing is overwritten: if a name is taken, the
            imported entry gets a number, e.g. “Payroll (2)”, and the result
            lists every rename. Tags travel with the entries. A pack holds
            neither recipients nor sending profiles nor results, but attachments
            of emails are included, so treat the file like the templates
            themselves. Auditors can export, not import.
          </p>
        </DocSection>

        <DocSection id="training" title="Risk and training plan">
          <p>
            The dashboard and the <Link to="/training">Training plan</Link> sum
            up every campaign of the organization: what recipients did (pie
            charts), which departments are most susceptible, and a suggestion
            per person. Departments come from the <em>Position</em> column of
            your recipients, so fill it in when importing.
          </p>
          <ul className="list-disc space-y-1.5 pl-5">
            <li>
              <strong>High risk</strong> — submitted data, or clicked in two or
              more campaigns: train within 14 days, test again 30 days after the
              last failure.
            </li>
            <li>
              <strong>Medium risk</strong> — clicked once or opened an
              attachment: short refresher within 30 days, test again after 90.
            </li>
            <li>
              <strong>Low risk</strong> — never clicked: next routine test 180
              days after the last one.
            </li>
          </ul>
          <p>
            These are rules of thumb, not a verdict on a person. An email that
            was deleted unread cannot be told apart from one that was ignored;
            both count as <em>No reaction</em>. The plan can be exported as CSV.
          </p>
        </DocSection>

        <DocSection id="roles" title="Roles and organizations">
          <p>
            An organization is one company. Its recipients, emails, landing
            pages, sending profiles and campaigns belong to the organization and
            are shared by everyone who signs in for it. Nothing is visible from
            one organization to another.
          </p>
          <ul className="list-disc space-y-1.5 pl-5">
            <li>
              <strong>User</strong> — works with everything in their
              organization.
            </li>
            <li>
              <strong>Auditor</strong> — reads the campaigns, results, reports
              and exports of their organization and changes nothing. Buttons
              that create, edit or delete are hidden, and the API key of an
              auditor is refused for anything but reading. An auditor can still
              change their own password and API key.
            </li>
            <li>
              <strong>Org Admin</strong> — also manages the logins of their
              organization.
            </li>
            <li>
              <strong>Super Admin</strong> — the root account. Sees{" "}
              <Link to="/overview">all organizations</Link> side by side,
              creates and deletes them, and can open any of them.
            </li>
          </ul>
          <p>
            <strong>Working as root.</strong> Create one organization per
            customer under <Link to="/organizations">Organizations</Link>. Open
            it — from the overview, the organizations list or the{" "}
            <em>Working in</em> switcher at the top of the sidebar — and
            everything you see and create (recipients, emails, landing pages,
            campaigns, reports) is that customer&rsquo;s only. Choose{" "}
            <em>All organizations</em> in the switcher to return to the
            overview. A customer does not need a login of their own; add one
            under <Link to="/users">Users</Link> only if they should see their
            own results.
          </p>
          <p>
            A new account gets a temporary password and has to choose its own at
            the first sign-in. To use another account, open the menu at the
            bottom of the sidebar and choose <em>Switch account</em>.
          </p>
        </DocSection>

        <DocSection id="security-keys" title="Security keys">
          <p>
            A security key is a second step after the password: a USB or NFC
            key, or a passkey of your device (Windows Hello, Touch ID, your
            phone). It only answers on the real address of this dashboard, so a
            password that was typed into a fake page is not enough to sign in as
            you.
          </p>
          <ul className="list-disc space-y-1.5 pl-5">
            <li>
              <strong>Register.</strong> Open{" "}
              <Link to="/settings?tab=security">Settings → Security</Link>,
              choose <em>Add security key</em>, give it a name and touch the
              key. From then on it is asked for at every sign-in. Register a
              second key and keep it somewhere safe.
            </li>
            <li>
              <strong>Sign in.</strong> Enter your password, then touch the key
              when the browser asks. You have five minutes; after that, start
              again with the password.
            </li>
            <li>
              <strong>Required keys.</strong> An Org Admin can tick{" "}
              <em>Require a security key</em> under{" "}
              <Link to="/settings?tab=security">Settings → Security</Link>.
              Everyone in the organization who has no key registers one at their
              next sign-in, right after the password. The last key of an account
              can then not be deleted.
            </li>
            <li>
              <strong>Lost key.</strong> Ask an administrator of your
              organization. Under <Link to="/users">Users</Link> they choose{" "}
              <em>Reset keys</em>; you then sign in with your password and
              register a new key. The reset is written to the audit log.
            </li>
            <li>
              <strong>API keys.</strong> Scripts cannot touch a key, so an API
              key works without one. If your organization runs no scripts, an
              Org Admin should tick <em>Disable API keys</em>; the dashboard
              keeps working.
            </li>
          </ul>
          <p>
            You stay signed in for 12 hours or until you sign out. Security keys
            need the dashboard to be opened over HTTPS under its domain; if the
            Security tab says they are not set up, the operator of the server
            has to configure them (see <Code>docs/setup.md</Code>).
          </p>
        </DocSection>

        <DocSection id="differences" title="HookLine vs. GoPhish">
          <p>
            HookLine is built on GoPhish. If you know GoPhish, these are the
            differences that matter day to day:
          </p>
          <ul className="list-disc space-y-1.5 pl-5">
            <li>
              Organizations and the Super Admin role; GoPhish has a single
              tenant.
            </li>
            <li>
              Built-in German-language emails and landing pages, with awareness
              pages.
            </li>
            <li>
              Optional encryption of SMTP/IMAP passwords and captured form data
              in the database.
            </li>
            <li>
              The first sign-in always requires a new password; an API key is
              only shown to its own account.
            </li>
            <li>
              Sign-in with FIDO2 security keys, which an organization can make
              mandatory.
            </li>
            <li>
              GoPhish&apos;s &ldquo;Users &amp; Groups&rdquo; is called{" "}
              <em>Recipients</em> here, and &ldquo;Sending Profiles&rdquo; live
              under <em>Settings</em>.
            </li>
          </ul>
        </DocSection>

        <DocSection id="whats-new" title="What's new">
          {updates.map((u) => (
            <div key={u.version}>
              <p className="font-mono text-xs uppercase tracking-wider text-slate-500">
                {u.version}
              </p>
              <ul className="mt-2 list-disc space-y-1.5 pl-5">
                {u.items.map((item) => (
                  <li key={item}>{item}</li>
                ))}
              </ul>
            </div>
          ))}
        </DocSection>

        <DocSection id="gophish" title="GoPhish documentation">
          <p>
            Template variables, landing-page capture, mail headers and most
            other mechanics work exactly as in GoPhish, so its guide applies.
            These pages are on the internet and will not open on an instance
            without access to it.
          </p>
          <div className="grid gap-3 sm:grid-cols-2">
            <ExternalDoc
              href="https://docs.getgophish.com/user-guide/"
              title="GoPhish User Guide"
              text="Templates and their variables, landing pages, sending profiles, campaigns."
            />
            <ExternalDoc
              href="https://docs.getgophish.com/api-documentation/"
              title="GoPhish API Documentation"
              text="The API HookLine extends; see also the API page in this dashboard."
            />
          </div>
        </DocSection>
      </DocLayout>
    </div>
  );
}
