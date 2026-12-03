import { Link } from 'react-router-dom'
import { PageHeader } from '../components/ui'
import { Code, DocLayout, DocSection, ExternalDoc } from '../components/docs'

const toc = [
  { id: 'first-campaign', label: 'Your first campaign' },
  { id: 'results', label: 'Reading the results' },
  { id: 'roles', label: 'Roles and organizations' },
  { id: 'differences', label: 'HookLine vs. GoPhish' },
  { id: 'whats-new', label: "What's new" },
  { id: 'gophish', label: 'GoPhish documentation' },
]

// Newest first. Add an entry whenever the dashboard gains something an
// operator would notice.
const updates: { version: string; items: string[] }[] = [
  {
    version: 'December 2026',
    items: [
      'Emails and landing pages are separate sections, each with built-in templates and those created by you.',
      'Emails and landing pages can be written, customized from a template and edited in the dashboard, with a live preview.',
      'Campaigns can be created, scheduled and deleted in the dashboard.',
      'New Recipients page: groups with manual entry, pasted lists and CSV import.',
      'New Settings page: sending profiles with test email, reporting mailbox (IMAP), webhooks, password and API key.',
      'Users can be added, edited, locked and deleted; organizations renamed and deleted.',
      'Account menu in the sidebar for switching accounts and signing out.',
      'This User Guide and the API Documentation.',
      'Faster first load, database indexes and updated backend dependencies.',
    ],
  },
]

export default function Guide() {
  return (
    <div className="space-y-8">
      <PageHeader
        title="User Guide"
        description="How to run a phishing simulation with HookLine. For authorized security-awareness training only."
      />
      <DocLayout toc={toc}>
        <DocSection id="first-campaign" title="Your first campaign">
          <p>A campaign is assembled from four building blocks. Set them up in this order, then create the campaign:</p>
          <ol className="list-decimal space-y-2.5 pl-5">
            <li>
              <strong>Sending profile.</strong> Under <Link to="/settings">Settings → Sending profiles</Link>, enter the
              SMTP server and the sender address. Use <em>Send test</em> to check that mail really leaves the server
              before you rely on it.
            </li>
            <li>
              <strong>Recipients.</strong> Under <Link to="/recipients">Recipients</Link>, create a group and add people
              by hand, by pasting a list, or from a CSV file with the columns first name, last name, email, position.
            </li>
            <li>
              <strong>Email.</strong> Under <Link to="/emails">Emails</Link>, the tab <em>Built-in templates</em> holds
              ready-made emails: open one, look at the preview and choose <em>Add to my emails</em>, or{' '}
              <em>Customize first</em> to change it before saving. <em>Create email</em> starts from an empty one. What
              you added or wrote is under <em>Created by you</em> and can be edited there.
            </li>
            <li>
              <strong>Landing page.</strong> <Link to="/landing-pages">Landing pages</Link> works the same way: take a
              built-in page, customize one, or create your own. Adding a built-in email can add its matching landing
              page in the same step.
            </li>
            <li>
              <strong>Campaign.</strong> Under <Link to="/campaigns?new=1">Campaigns → New campaign</Link>, pick the
              template, landing page, sending profile and groups. Leave <em>Launch</em> empty to send at once, or set a
              time to schedule it.
            </li>
          </ol>
          <p>
            The <strong>phishing URL</strong> of a campaign is the address recipients reach when they click. With the
            Docker deployment it must be <Code>https://&lt;your domain&gt;/landing</Code>; only <Code>/landing</Code>,{' '}
            <Code>/track</Code> and <Code>/report</Code> are routed to the phishing server.
          </p>
        </DocSection>

        <DocSection id="results" title="Reading the results">
          <p>
            Open a campaign to see its funnel: <strong>sent → opened → clicked → submitted</strong>, plus how many
            recipients <strong>reported</strong> the email. Below it are the figures per position, every recipient with
            their current status, and the timeline of events.
          </p>
          <p>
            &ldquo;Opened&rdquo; relies on a tracking image, which many mail clients block; treat it as a lower bound.
            Clicks and submissions are exact. Results can be exported as PDF or Excel from the campaign page.
          </p>
          <p>
            To count reports, set up the <Link to="/settings?tab=mailbox">reporting mailbox</Link>: employees forward
            suspicious mail to it, and HookLine marks the matching recipient as having reported.
          </p>
        </DocSection>

        <DocSection id="roles" title="Roles and organizations">
          <p>
            Every user belongs to one organization. Groups, templates, landing pages and sending profiles belong to the
            user who created them.
          </p>
          <ul className="list-disc space-y-1.5 pl-5">
            <li>
              <strong>User</strong> — runs campaigns and sees only their own.
            </li>
            <li>
              <strong>Org Admin</strong> — also manages the users of their organization and sees every campaign in it.
            </li>
            <li>
              <strong>Super Admin</strong> — manages all organizations and their users, and the instance-wide webhooks.
            </li>
          </ul>
          <p>
            A new account gets a temporary password and has to choose its own at the first sign-in. To use another
            account, open the menu at the bottom of the sidebar and choose <em>Switch account</em>.
          </p>
        </DocSection>

        <DocSection id="differences" title="HookLine vs. GoPhish">
          <p>HookLine is built on GoPhish. If you know GoPhish, these are the differences that matter day to day:</p>
          <ul className="list-disc space-y-1.5 pl-5">
            <li>Organizations and the Super Admin role; GoPhish has a single tenant.</li>
            <li>Built-in German-language emails and landing pages, with awareness pages.</li>
            <li>Optional encryption of SMTP/IMAP passwords and captured form data in the database.</li>
            <li>The first sign-in always requires a new password; an API key is only shown to its own account.</li>
            <li>
              GoPhish&apos;s &ldquo;Users &amp; Groups&rdquo; is called <em>Recipients</em> here, and &ldquo;Sending
              Profiles&rdquo; live under <em>Settings</em>.
            </li>
          </ul>
        </DocSection>

        <DocSection id="whats-new" title="What's new">
          {updates.map((u) => (
            <div key={u.version}>
              <p className="font-mono text-xs uppercase tracking-wider text-slate-500">{u.version}</p>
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
            Template variables, landing-page capture, mail headers and most other mechanics work exactly as in GoPhish,
            so its guide applies. These pages are on the internet and will not open on an instance without access to it.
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
  )
}
