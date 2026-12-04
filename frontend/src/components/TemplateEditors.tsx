import {
  useEffect,
  useRef,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";
import {
  attachmentsApi,
  pagesApi,
  templatesApi,
  type Attachment,
  type AttachmentInfo,
  type EmailTemplate,
  type LandingPage,
} from "../lib/api";
import { errorMessage } from "../lib/useLoad";
import { escapeHtml } from "../lib/format";
import { Alert, Button, Checkbox, Dialog, Field, inputClass } from "./ui";
import HtmlPreview from "./HtmlPreview";
import { TagInput } from "./tags";
import { useTags } from "../lib/tags";

// Placeholders the server fills in per recipient when it sends an email or
// serves a landing page.
const PLACEHOLDERS: { token: string; label: string }[] = [
  { token: "{{.FirstName}}", label: "First name" },
  { token: "{{.LastName}}", label: "Last name" },
  { token: "{{.Email}}", label: "Email" },
  { token: "{{.Position}}", label: "Position" },
  { token: "{{.From}}", label: "Sender" },
  { token: "{{.URL}}", label: "Phishing link" },
];

const TRACKER = "{{.Tracker}}";

const EMAIL_STARTER = `<html>
<body style="font-family: Arial, sans-serif; font-size: 15px; color: #222;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>…</p>
  <p><a href="{{.URL}}">Hier klicken</a></p>
  <p>Mit freundlichen Grüßen</p>
</body>
</html>`;

const PAGE_STARTER = `<html>
<body style="font-family: Arial, sans-serif; max-width: 360px; margin: 80px auto;">
  <h2>Anmeldung</h2>
  <form method="post">
    <p><input name="username" placeholder="Benutzername" style="width:100%;padding:8px"></p>
    <p><input name="password" type="password" placeholder="Passwort" style="width:100%;padding:8px"></p>
    <p><button type="submit" style="padding:8px 16px">Anmelden</button></p>
  </form>
</body>
</html>`;

// The attachment types the server accepts (models.AllowedAttachmentExtensions).
const ATTACHMENT_TYPES =
  ".xlsx,.docx,.pptx,.xlsm,.docm,.pptm,.xltm,.dotm,.potm,.pdf,.png,.jpg,.jpeg,.gif,.txt,.csv,.ics";
const MAX_ATTACHMENT_BYTES = 10 * 1024 * 1024;
const ATTACHMENT_TRACKING_PATH = "/track/attachment";

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

function readBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => {
      const url = String(reader.result);
      resolve(url.slice(url.indexOf(",") + 1));
    };
    reader.onerror = () =>
      reject(reader.error ?? new Error("Could not read the file"));
    reader.readAsDataURL(file);
  });
}

/**
 * The files sent with the email. Each file is checked by the server when
 * it is added (no macros, programs or active content) and Office files are
 * searched for the tracking address that reports an opened attachment.
 */
function AttachmentsField({
  value,
  onChange,
}: {
  value: Attachment[];
  onChange: (value: Attachment[]) => void;
}) {
  const [info, setInfo] = useState<Record<string, AttachmentInfo>>({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const fileInput = useRef<HTMLInputElement>(null);

  // Look at the files the template already had, once.
  const [initial] = useState(value);
  useEffect(() => {
    for (const a of initial) {
      attachmentsApi
        .inspect(a)
        .then((i) => setInfo((prev) => ({ ...prev, [a.name]: i })))
        .catch(() => {});
    }
  }, [initial]);

  async function add(file: File) {
    setError(null);
    if (file.size > MAX_ATTACHMENT_BYTES) {
      setError(`${file.name} is larger than 10 MB.`);
      return;
    }
    if (value.some((a) => a.name === file.name)) {
      setError(
        `An attachment named ${file.name} is already there. Remove it first to replace it.`,
      );
      return;
    }
    setBusy(true);
    try {
      const attachment: Attachment = {
        name: file.name,
        type: file.type || "application/octet-stream",
        content: await readBase64(file),
      };
      const result = await attachmentsApi.inspect(attachment);
      if (!result.allowed) {
        setError(
          `${file.name} cannot be sent: ${result.message ?? "the file type is not allowed."}`,
        );
        return;
      }
      setInfo((prev) => ({ ...prev, [file.name]: result }));
      onChange([...value, attachment]);
    } catch (err) {
      setError(errorMessage(err, "Could not check the file"));
    } finally {
      setBusy(false);
      if (fileInput.current) fileInput.current.value = "";
    }
  }

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between">
        <span className="text-sm text-slate-200">Attachments</span>
        <Button
          variant="secondary"
          size="sm"
          disabled={busy}
          onClick={() => fileInput.current?.click()}
        >
          {busy ? "Checking…" : "Add file"}
        </Button>
        <input
          ref={fileInput}
          type="file"
          accept={ATTACHMENT_TYPES}
          className="hidden"
          aria-label="Attachment file"
          onChange={(e) => {
            const file = e.target.files?.[0];
            if (file) void add(file);
          }}
        />
      </div>
      {error && <Alert>{error}</Alert>}
      {value.length > 0 && (
        <ul className="divide-y divide-slate-800 rounded-md border border-slate-800">
          {value.map((a) => {
            const i = info[a.name];
            return (
              <li
                key={a.name}
                className="flex items-start justify-between gap-3 px-3 py-2 text-sm"
              >
                <span className="min-w-0">
                  <span className="block truncate text-slate-200">
                    {a.name}
                  </span>
                  <span className="block text-xs text-slate-500">
                    {i ? formatSize(i.size) : "Checking…"}
                    {i && i.macros && " · contains macros"}
                    {i &&
                      (i.tracking
                        ? " · tracking address found: opening is recorded"
                        : i.tracking_possible
                          ? " · no tracking address: opening is not recorded"
                          : " · opening cannot be recorded for this file type")}
                    {i && !i.allowed && ` · refused when saved: ${i.message}`}
                  </span>
                </span>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() =>
                    onChange(value.filter((x) => x.name !== a.name))
                  }
                >
                  Remove
                </Button>
              </li>
            );
          })}
        </ul>
      )}
      <p className="text-xs text-slate-500">
        Excel, Word or PowerPoint (with or without macros: .xlsx/.xlsm,
        .docx/.docm, .pptx/.pptm), PDF, images or text, up to 10 MB. To see who
        opens the file, put the address{" "}
        <code className="text-slate-300">
          https://your-phishing-domain{ATTACHMENT_TRACKING_PATH}
        </code>{" "}
        into it — any address ending in{" "}
        <code className="text-slate-300">{ATTACHMENT_TRACKING_PATH}</code> will
        do, and HookLine replaces it with each recipient’s own when it sends.
        Two ways: a linked picture (Insert → Pictures → Link to File) whose
        address is that, or, in a macro file, a macro that reads the address
        from a cell, a defined name or a document property and loads it on open.
        The recipient must enable editing (and, for a macro, allow macros), so a
        missing open does not prove the file stayed closed.
      </p>
    </div>
  );
}

/** A code textarea with buttons that insert a placeholder at the cursor. */
function CodeField({
  value,
  onChange,
  placeholders = PLACEHOLDERS,
  rows = 18,
}: {
  value: string;
  onChange: (value: string) => void;
  placeholders?: typeof PLACEHOLDERS;
  rows?: number;
}) {
  const ref = useRef<HTMLTextAreaElement>(null);

  function insert(token: string) {
    const el = ref.current;
    const start = el?.selectionStart ?? value.length;
    const end = el?.selectionEnd ?? value.length;
    onChange(value.slice(0, start) + token + value.slice(end));
    // Put the cursor behind the inserted token once React has re-rendered.
    requestAnimationFrame(() => {
      el?.focus();
      el?.setSelectionRange(start + token.length, start + token.length);
    });
  }

  return (
    <div>
      {placeholders.length > 0 && (
        <div className="mb-1.5 flex flex-wrap items-center gap-1.5">
          <span className="text-xs text-slate-500">Insert:</span>
          {placeholders.map((p) => (
            <button
              key={p.token}
              type="button"
              title={p.token}
              onClick={() => insert(p.token)}
              className="rounded border border-slate-700 px-1.5 py-0.5 text-xs text-slate-300 hover:border-slate-500 hover:text-slate-50"
            >
              {p.label}
            </button>
          ))}
        </div>
      )}
      <textarea
        ref={ref}
        rows={rows}
        spellCheck={false}
        className={`${inputClass} resize-y font-mono text-xs leading-relaxed`}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </div>
  );
}

function PaneTabs<T extends string>({
  tabs,
  value,
  onChange,
}: {
  tabs: { id: T; label: string }[];
  value: T;
  onChange: (id: T) => void;
}) {
  return (
    <div className="mb-2 flex gap-1">
      {tabs.map((t) => (
        <button
          key={t.id}
          type="button"
          onClick={() => onChange(t.id)}
          className={`rounded px-2.5 py-1 text-xs font-medium ${
            value === t.id
              ? "bg-slate-800 text-slate-50"
              : "text-slate-400 hover:text-slate-200"
          }`}
        >
          {t.label}
        </button>
      ))}
    </div>
  );
}

function EditorShell({
  title,
  onClose,
  onSubmit,
  saving,
  error,
  left,
  right,
}: {
  title: string;
  onClose: () => void;
  onSubmit: (e: FormEvent) => void;
  saving: boolean;
  error: string | null;
  left: ReactNode;
  right: ReactNode;
}) {
  return (
    <Dialog title={title} size="xl" onClose={onClose} dismissOnBackdrop={false}>
      <form onSubmit={onSubmit} className="space-y-4">
        <div className="grid gap-6 lg:grid-cols-2">
          <div className="space-y-4">{left}</div>
          <div>{right}</div>
        </div>
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? "Saving…" : "Save"}
          </Button>
        </div>
      </form>
    </Dialog>
  );
}

function PreviewPane({
  html,
  title,
  note,
}: {
  html: string;
  title: string;
  note: string;
}) {
  return (
    <div className="lg:sticky lg:top-0">
      <span className="mb-1.5 block text-xs font-medium uppercase tracking-wider text-slate-400">
        Preview
      </span>
      <div className="rounded-md border border-slate-700">
        <HtmlPreview html={html} title={title} />
      </div>
      <p className="mt-2 text-xs text-slate-500">{note}</p>
    </div>
  );
}

// ---- Email template ----

export type TemplateSeed = Pick<
  EmailTemplate,
  "name" | "subject" | "html" | "text"
>;
export type PageSeed = Pick<
  LandingPage,
  | "name"
  | "html"
  | "capture_credentials"
  | "capture_passwords"
  | "redirect_url"
  | "awareness_enabled"
  | "awareness_html"
>;

/**
 * Edits `template`, or creates a new one when it is null. A new template
 * starts from `seed` (a built-in template being customized) if given.
 */
export function TemplateEditor({
  template,
  seed,
  onClose,
  onSaved,
}: {
  template: EmailTemplate | null;
  seed?: TemplateSeed;
  onClose: () => void;
  onSaved: () => void;
}) {
  const start = template ?? seed;
  const [name, setName] = useState(start?.name ?? "");
  const [subject, setSubject] = useState(start?.subject ?? "");
  const [envelopeSender, setEnvelopeSender] = useState(
    template?.envelope_sender ?? "",
  );
  const [html, setHtml] = useState(start ? start.html : EMAIL_STARTER);
  const [text, setText] = useState(start?.text ?? "");
  const [pane, setPane] = useState<"html" | "text">("html");
  const [tags, setTags] = useState<string[]>(template?.tags ?? []);
  const [attachments, setAttachments] = useState<Attachment[]>(
    template?.attachments ?? [],
  );
  const { tags: knownTags } = useTags();
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const tracked = html.includes(TRACKER);
  function setTracked(on: boolean) {
    if (on === tracked) return;
    if (!on) setHtml(html.split(TRACKER).join(""));
    else if (/<\/body>/i.test(html))
      setHtml(html.replace(/<\/body>/i, `${TRACKER}</body>`));
    else setHtml(html + TRACKER);
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      setError("Enter a name for the template.");
      return;
    }
    if (!html.trim() && !text.trim()) {
      setError("The email needs an HTML or a plain-text body.");
      return;
    }
    setSaving(true);
    setError(null);
    const body = {
      name: name.trim(),
      subject,
      envelope_sender: envelopeSender.trim(),
      html,
      text,
      attachments,
      tags,
    };
    try {
      if (template) await templatesApi.update({ ...body, id: template.id });
      else await templatesApi.create(body);
      onSaved();
    } catch (err) {
      setError(errorMessage(err, "Could not save the template"));
      setSaving(false);
    }
  }

  return (
    <EditorShell
      title={
        template
          ? `Edit ${template.name}`
          : seed
            ? "New email from template"
            : "New email"
      }
      onClose={onClose}
      onSubmit={handleSubmit}
      saving={saving}
      error={error}
      left={
        <>
          <Field label="Template name">
            <input
              className={inputClass}
              value={name}
              onChange={(e) => setName(e.target.value)}
              autoFocus
            />
          </Field>
          <Field label="Subject">
            <input
              className={inputClass}
              value={subject}
              onChange={(e) => setSubject(e.target.value)}
            />
          </Field>
          <Field
            label="Sender shown to the recipient"
            hint="Optional, e.g. HR Service <hr-service@example.com>. Empty: the sending profile's address."
          >
            <input
              className={inputClass}
              value={envelopeSender}
              onChange={(e) => setEnvelopeSender(e.target.value)}
            />
          </Field>
          <Field
            label="Tags"
            hint="Optional labels to find and filter this email, e.g. a language or a department."
          >
            <TagInput value={tags} onChange={setTags} suggestions={knownTags} />
          </Field>
          <div>
            <PaneTabs
              value={pane}
              onChange={setPane}
              tabs={[
                { id: "html", label: "HTML body" },
                { id: "text", label: "Plain-text body" },
              ]}
            />
            {pane === "html" ? (
              <CodeField value={html} onChange={setHtml} />
            ) : (
              <CodeField value={text} onChange={setText} />
            )}
          </div>
          <Checkbox
            label="Track opens"
            hint="Adds an invisible tracking image to the HTML body."
            checked={tracked}
            onChange={setTracked}
          />
          <AttachmentsField value={attachments} onChange={setAttachments} />
        </>
      }
      right={
        <PreviewPane
          html={
            html ||
            `<pre style="font:14px system-ui;white-space:pre-wrap;padding:16px">${escapeHtml(text)}</pre>`
          }
          title="Email preview"
          note="Shown with sample data (Anna Beispiel). The phishing link is filled in per recipient when the campaign sends."
        />
      }
    />
  );
}

// ---- Landing page ----

/** Like TemplateEditor, for landing pages. */
export function PageEditor({
  page,
  seed,
  onClose,
  onSaved,
}: {
  page: LandingPage | null;
  seed?: PageSeed;
  onClose: () => void;
  onSaved: () => void;
}) {
  const start = page ?? seed;
  const [name, setName] = useState(start?.name ?? "");
  const [html, setHtml] = useState(start ? start.html : PAGE_STARTER);
  const [capture, setCapture] = useState(start?.capture_credentials ?? true);
  const [capturePasswords, setCapturePasswords] = useState(
    start?.capture_passwords ?? false,
  );
  const [redirect, setRedirect] = useState(start?.redirect_url ?? "");
  const [awareness, setAwareness] = useState(start?.awareness_enabled ?? false);
  const [awarenessHtml, setAwarenessHtml] = useState(
    start?.awareness_html ?? "",
  );
  const [pane, setPane] = useState<"page" | "awareness">("page");
  const [tags, setTags] = useState<string[]>(page?.tags ?? []);
  const { tags: knownTags } = useTags();
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      setError("Enter a name for the landing page.");
      return;
    }
    if (awareness && !awarenessHtml.trim()) {
      setError("The awareness page is switched on but empty.");
      return;
    }
    setSaving(true);
    setError(null);
    const body = {
      name: name.trim(),
      html,
      capture_credentials: capture,
      capture_passwords: capture && capturePasswords,
      redirect_url: redirect.trim(),
      awareness_enabled: awareness,
      awareness_html: awarenessHtml,
      tags,
    };
    try {
      if (page) await pagesApi.update({ ...body, id: page.id });
      else await pagesApi.create(body);
      onSaved();
    } catch (err) {
      setError(errorMessage(err, "Could not save the landing page"));
      setSaving(false);
    }
  }

  return (
    <EditorShell
      title={
        page
          ? `Edit ${page.name}`
          : seed
            ? "New landing page from template"
            : "New landing page"
      }
      onClose={onClose}
      onSubmit={handleSubmit}
      saving={saving}
      error={error}
      left={
        <>
          <Field label="Page name">
            <input
              className={inputClass}
              value={name}
              onChange={(e) => setName(e.target.value)}
              autoFocus
            />
          </Field>
          <Field
            label="Tags"
            hint="Optional labels to find and filter this page."
          >
            <TagInput value={tags} onChange={setTags} suggestions={knownTags} />
          </Field>
          <div>
            <PaneTabs
              value={pane}
              onChange={setPane}
              tabs={[
                { id: "page", label: "Landing page HTML" },
                { id: "awareness", label: "Awareness page HTML" },
              ]}
            />
            {pane === "page" ? (
              <CodeField
                value={html}
                onChange={setHtml}
                placeholders={[]}
                rows={16}
              />
            ) : (
              <CodeField
                value={awarenessHtml}
                onChange={setAwarenessHtml}
                placeholders={PLACEHOLDERS.slice(0, 4)}
                rows={16}
              />
            )}
          </div>
          <div className="space-y-2.5">
            <Checkbox
              label="Record what is submitted in the page's form"
              hint="Counts the recipient as “submitted data”."
              checked={capture}
              onChange={setCapture}
            />
            <Checkbox
              label="Also store submitted passwords"
              hint="Off: password fields are discarded and only the other fields are kept."
              checked={capture && capturePasswords}
              onChange={setCapturePasswords}
              disabled={!capture}
            />
            <Checkbox
              label="Show the awareness page after the form is submitted"
              hint="The “this was a simulation” page. Takes precedence over the redirect."
              checked={awareness}
              onChange={setAwareness}
            />
          </div>
          <Field
            label="Redirect after submitting"
            hint="Optional address the recipient is sent to afterwards."
          >
            <input
              className={`${inputClass} font-mono`}
              value={redirect}
              onChange={(e) => setRedirect(e.target.value)}
              placeholder="https://"
              disabled={awareness}
            />
          </Field>
        </>
      }
      right={
        <PreviewPane
          html={pane === "page" ? html : awarenessHtml}
          title="Page preview"
          note="Scripts, links and forms are disabled in the preview."
        />
      }
    />
  );
}
