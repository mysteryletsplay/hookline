// HookLine API client.
//
// Auth model: the backend's /api/ routes are protected by RequireAPIKey,
// which accepts `Authorization: Bearer <token>` (internal/middleware). The
// token this client sends is the one of its login session, which expires
// and ends with a logout; a script would send the API key of a user
// instead. POST /api/login exchanges username and password for the session
// and, for an account with a security key, continues at
// /api/login/webauthn (internal/controllers/api/login.go, webauthn.go).
// Those two are the only calls made without the Authorization header.

import {
  createCredential,
  getCredential,
  type WebAuthnOptions,
} from "./webauthn";

const API_BASE = import.meta.env.VITE_API_BASE ?? "/api";
const STORAGE_KEY = "hookline_api_key";

export class ApiError extends Error {
  status: number;
  // Set by POST /api/login when the credentials were right but the account
  // has to choose a new password before it gets an API key.
  passwordChangeRequired: boolean;
  constructor(message: string, status: number, passwordChangeRequired = false) {
    super(message);
    this.status = status;
    this.passwordChangeRequired = passwordChangeRequired;
  }
}

// The session token. sessionStorage, not localStorage: it is a full-access
// credential, so it should not outlive the tab. (The name of the storage
// key dates from when this was the API key itself.)
export function getStoredApiKey(): string | null {
  return sessionStorage.getItem(STORAGE_KEY);
}

export function setStoredApiKey(key: string | null): void {
  if (key) {
    sessionStorage.setItem(STORAGE_KEY, key);
  } else {
    sessionStorage.removeItem(STORAGE_KEY);
  }
}

// The organization a Super Admin has opened. While one is set, every request
// carries it in X-Organization-Id and the server works inside that
// organization instead of the account's own (internal/middleware:
// activeOrganization). The server refuses the header from anyone else.
const ACTIVE_ORG_KEY = "hookline_active_org";

export interface ActiveOrganization {
  id: number;
  name: string;
}

export function getActiveOrganization(): ActiveOrganization | null {
  const raw = sessionStorage.getItem(ACTIVE_ORG_KEY);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as ActiveOrganization;
  } catch {
    return null;
  }
}

export function setActiveOrganization(org: ActiveOrganization | null): void {
  if (org) {
    sessionStorage.setItem(
      ACTIVE_ORG_KEY,
      JSON.stringify({ id: org.id, name: org.name }),
    );
  } else {
    sessionStorage.removeItem(ACTIVE_ORG_KEY);
  }
}

function authHeaders(init?: HeadersInit): Headers {
  const headers = new Headers(init);
  const apiKey = getStoredApiKey();
  if (apiKey) {
    headers.set("Authorization", `Bearer ${apiKey}`);
    const org = getActiveOrganization();
    if (org) headers.set("X-Organization-Id", String(org.id));
  }
  return headers;
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = authHeaders(options.headers);
  headers.set("Content-Type", "application/json");
  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const text = await res.text();
  const data = text ? JSON.parse(text) : null;
  if (!res.ok) {
    // The session has expired or was ended (sign-out elsewhere, a reset by
    // an administrator): back to the login page.
    if (res.status === 401 && getStoredApiKey() && !path.startsWith("/login")) {
      sessionStorage.clear();
      window.location.assign("/login");
    }
    const message =
      data?.message ||
      data?.Message ||
      `Request failed with status ${res.status}`;
    throw new ApiError(
      message,
      res.status,
      data?.password_change_required === true,
    );
  }
  return data as T;
}

export const api = {
  get: <T>(path: string) => request<T>(path, { method: "GET" }),
  post: <T>(path: string, body?: unknown) =>
    request<T>(path, {
      method: "POST",
      body: body !== undefined ? JSON.stringify(body) : undefined,
    }),
  put: <T>(path: string, body?: unknown) =>
    request<T>(path, {
      method: "PUT",
      body: body !== undefined ? JSON.stringify(body) : undefined,
    }),
  delete: <T>(path: string) => request<T>(path, { method: "DELETE" }),
};

// Downloads a binary response (PDF/Excel exports) and saves it via the
// browser, going through fetch (rather than a plain <a href>) so the
// Authorization header carrying the API key is actually sent.
export async function downloadFile(
  path: string,
  filename: string,
): Promise<void> {
  const res = await fetch(`${API_BASE}${path}`, { headers: authHeaders() });
  if (!res.ok) {
    throw new ApiError(`Download failed with status ${res.status}`, res.status);
  }
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

// ---- Domain types (mirroring the Go JSON tags) ----

export interface Role {
  slug: string;
  name: string;
  description: string;
}

export interface ApiMessage {
  success: boolean;
  message: string;
}

export interface Organization {
  id: number;
  name: string;
  slug: string;
  created_date: string;
  modified_date: string;
  require_fido2?: boolean;
  api_keys_disabled?: boolean;
}

export interface User {
  id: number;
  username: string;
  // Only filled in for the signed-in account itself; empty for every other user.
  api_key: string;
  role: Role;
  organization?: Organization;
  organization_id: number;
  password_change_required: boolean;
  account_locked: boolean;
  last_login: string;
  /** Number of registered security keys. Filled in at login and in the user list. */
  security_keys?: number;
}

export interface Campaign {
  id: number;
  name: string;
  created_date: string;
  launch_date: string;
  send_by_date?: string;
  completed_date?: string;
  status: string;
  template: { name: string };
  page: { name: string };
  results: unknown[];
  groups: unknown[];
  scrub_on_complete: boolean;
  scrubbed_date: string | null;
  auto_complete_after_days: number;
}

// ---- Campaign reporting & analytics ----
// Mirrors models.CampaignStats / CampaignSummary / Result / Event /
// PositionStats / RecipientHistoryEntry (internal/models/campaign.go,
// result.go, campaign_reports.go).

export interface CampaignStats {
  total: number;
  sent: number;
  opened: number;
  clicked: number;
  submitted_data: number;
  email_reported: number;
  /** Recipients who opened an attachment of the email (its tracking picture loaded). */
  attachment_opened: number;
  error: number;
}

export interface CampaignSummary {
  id: number;
  created_date: string;
  launch_date: string;
  send_by_date?: string;
  completed_date?: string;
  status: string;
  name: string;
  /** An anonymous campaign: its personal data is removed when it is completed. */
  scrub_on_complete: boolean;
  /** Set once the personal data was removed. */
  scrubbed_date: string | null;
  /** Days after the send-by (or launch) date at which the campaign completes itself; 0 = never. */
  auto_complete_after_days: number;
  stats: CampaignStats;
  tags?: string[];
}

export interface CampaignSummaries {
  total: number;
  campaigns: CampaignSummary[];
}

export interface Result {
  id: string;
  status: string;
  ip: string;
  latitude: number;
  longitude: number;
  send_date: string;
  reported: boolean;
  /** The recipient opened an attachment of the email. */
  attachment_opened: boolean;
  modified_date: string;
  email: string;
  first_name: string;
  last_name: string;
  position: string;
}

export interface CampaignEvent {
  campaign_id: number;
  email: string;
  time: string;
  message: string;
  details: string;
}

export interface CampaignResults {
  id: number;
  name: string;
  status: string;
  scrubbed_date: string | null;
  results: Result[];
  timeline: CampaignEvent[];
}

export interface PositionStats {
  position: string;
  stats: CampaignStats;
}

export interface RecipientHistoryEntry {
  campaign_id: number;
  campaign_name: string;
  status: string;
  reported: boolean;
  attachment_opened: boolean;
  send_date: string;
  modified_date: string;
}

// ---- Auth ----

export interface LoginResponse {
  success: boolean;
  message: string;
  token?: string;
  password_change_required?: boolean;
  user?: User;
  login_token?: string;
  webauthn?: { mode: "login" | "register"; options: WebAuthnOptions };
}

/**
 * The password was right, and the login continues with a security key:
 * "login" uses a registered one, "register" sets up the first one because
 * the account must have a key.
 */
export interface SecurityKeyStep {
  loginToken: string;
  mode: "login" | "register";
  options: WebAuthnOptions;
}

function signedIn(res: LoginResponse): User {
  if (!res.success || !res.token || !res.user) {
    throw new ApiError(res.message || "Login failed", 401);
  }
  setStoredApiKey(res.token);
  return res.user;
}

// newPassword is only sent when the server asked for it (ApiError with
// passwordChangeRequired set). Resolves with the user, or with the
// security key step that completeSecurityKeyLogin finishes.
export async function login(
  username: string,
  password: string,
  newPassword?: string,
): Promise<User | SecurityKeyStep> {
  const res = await request<LoginResponse>("/login", {
    method: "POST",
    body: JSON.stringify({ username, password, new_password: newPassword }),
  });
  if (res.login_token && res.webauthn) {
    return {
      loginToken: res.login_token,
      mode: res.webauthn.mode,
      options: res.webauthn.options,
    };
  }
  return signedIn(res);
}

/**
 * Asks the security key and completes the login. A DOMException means the
 * browser returned nothing (cancelled, timed out): the step can be tried
 * again. An ApiError means the server refused it, which uses the step up.
 */
export async function completeSecurityKeyLogin(
  step: SecurityKeyStep,
  name?: string,
): Promise<User> {
  const credential =
    step.mode === "register"
      ? await createCredential(step.options)
      : await getCredential(step.options);
  const res = await request<LoginResponse>("/login/webauthn", {
    method: "POST",
    body: JSON.stringify({ login_token: step.loginToken, name, credential }),
  });
  return signedIn(res);
}

export function logout(): void {
  // End the session on the server too; signing out works even if that fails.
  const headers = authHeaders({ "Content-Type": "application/json" });
  if (getStoredApiKey())
    void fetch(`${API_BASE}/logout`, { method: "POST", headers }).catch(
      () => undefined,
    );
  setStoredApiKey(null);
  setActiveOrganization(null);
}

// ---- Security keys (FIDO2/WebAuthn) ----
// Mirrors internal/controllers/api/webauthn.go.

export interface SecurityKey {
  id: number;
  name: string;
  aaguid: string;
  transports: string;
  backup_eligible: boolean;
  created_date: string;
  last_used_date: string;
}

export interface SecurityKeyOverview {
  /** The server has a webauthn configuration: keys can be registered. */
  configured: boolean;
  rp_id: string;
  /** The policy demands a key of this account: the last one cannot be deleted. */
  required: boolean;
  credentials: SecurityKey[];
}

export interface OrganizationSecurity {
  require_fido2: boolean;
  api_keys_disabled: boolean;
  webauthn_configured: boolean;
}

export const securityKeysApi = {
  list: () => api.get<SecurityKeyOverview>("/webauthn/credentials"),
  /** Runs the whole registration: challenge, security key, verification. */
  register: async (name: string) => {
    const begin = await api.post<{
      registration_token: string;
      options: WebAuthnOptions;
    }>("/webauthn/register/begin");
    const credential = await createCredential(begin.options);
    return api.post<SecurityKey>("/webauthn/register/finish", {
      registration_token: begin.registration_token,
      name,
      credential,
    });
  },
  rename: (id: number, name: string) =>
    api.put<SecurityKey>(`/webauthn/credentials/${id}`, { name }),
  remove: (id: number) => api.delete<ApiMessage>(`/webauthn/credentials/${id}`),
  /** Removes every key of another user and ends their sessions (Org Admin, Super Admin). */
  resetUser: (userId: number) =>
    api.delete<ApiMessage>(`/users/${userId}/webauthn`),
  policy: () => api.get<OrganizationSecurity>("/organizations/me/security"),
  setPolicy: (p: { require_fido2: boolean; api_keys_disabled: boolean }) =>
    api.put<OrganizationSecurity>("/organizations/me/security", p),
};

// ---- Organizations ----

export const organizationsApi = {
  list: () => api.get<Organization[]>("/organizations/"),
  get: (id: number) => api.get<Organization>(`/organizations/${id}`),
  current: () => api.get<Organization>("/organizations/me"),
  create: (org: Partial<Organization>) =>
    api.post<Organization>("/organizations/", org),
  update: (id: number, org: Partial<Organization>) =>
    api.put<Organization>(`/organizations/${id}`, org),
  remove: (id: number) => api.delete<ApiMessage>(`/organizations/${id}`),
  overview: () => api.get<OrganizationOverview[]>("/organizations/overview"),
};

// ---- Awareness analytics ----
// Mirrors internal/models/analytics.go.

// Delivered emails by the furthest step the recipient took. no_reaction,
// opened, clicked and submitted are exclusive and add up to delivered;
// reported and attachment_opened are independent of them. attachment_only
// counts the opened attachments of recipients who neither clicked nor
// submitted: a failure the exclusive buckets do not show.
export interface OutcomeCounts {
  delivered: number;
  no_reaction: number;
  opened: number;
  clicked: number;
  submitted: number;
  reported: number;
  attachment_opened: number;
  attachment_only: number;
  errors: number;
}

export type RiskLevel = "high" | "medium" | "low";

export interface RiskSummary {
  high: number;
  medium: number;
  low: number;
}

export interface PositionRisk {
  position: string;
  people: number;
  outcomes: OutcomeCounts;
  failure_rate: number;
  report_rate: number;
  risk: RiskLevel;
}

export interface RecipientRisk {
  email: string;
  first_name: string;
  last_name: string;
  position: string;
  campaigns: number;
  opened: number;
  clicked: number;
  submitted: number;
  reported: number;
  /** In how many campaigns the person opened the attachment. */
  attachment_opened: number;
  last_tested: string;
  last_failure: string | null;
  risk: RiskLevel;
  action: "train_now" | "refresher" | "routine";
  train_by: string | null;
  retest_on: string;
}

export interface OrganizationAnalytics {
  campaigns: number;
  /** Campaigns without personal data: in the totals and department figures, not in the list of people. */
  anonymized_campaigns: number;
  people: number;
  outcomes: OutcomeCounts;
  risk: RiskSummary;
  positions: PositionRisk[];
  recipients: RecipientRisk[];
  next_retest: string | null;
}

export interface OrganizationOverview extends Organization {
  users: number;
  groups: number;
  campaigns: number;
  people: number;
  outcomes: OutcomeCounts;
  risk: RiskSummary;
  next_retest: string | null;
}

export const analyticsApi = {
  get: () => api.get<OrganizationAnalytics>("/reports/analytics"),
};

// ---- Users ----

// What POST /users/ and PUT /users/{id} accept. On update the server takes
// every field as the new value, so always send the full set; an empty
// password leaves the stored one unchanged.
export interface UserInput {
  username: string;
  password?: string;
  role: string;
  organization_id?: number;
  password_change_required: boolean;
  account_locked: boolean;
}

export const usersApi = {
  list: () => api.get<User[]>("/users/"),
  get: (id: number) => api.get<User>(`/users/${id}`),
  create: (u: UserInput) => api.post<User>("/users/", u),
  update: (id: number, u: UserInput) => api.put<User>(`/users/${id}`, u),
  remove: (id: number) => api.delete<ApiMessage>(`/users/${id}`),
};

export const ROLES: { slug: string; name: string; description: string }[] = [
  {
    slug: "user",
    name: "User",
    description: "Runs campaigns with their own templates and groups",
  },
  {
    slug: "auditor",
    name: "Auditor",
    description: "Reads campaigns, results and reports; cannot change anything",
  },
  {
    slug: "admin",
    name: "Org Admin",
    description: "Also manages the users of their organization",
  },
  {
    slug: "super_admin",
    name: "Super Admin",
    description: "Manages every organization",
  },
];

// ---- Account ----

export const accountApi = {
  // Replaces the signed-in account's API key; the old one stops working.
  resetApiKey: async () => {
    const res = await api.post<ApiMessage & { data: string }>("/reset");
    setStoredApiKey(res.data);
    return res.data;
  },
};

// ---- Campaigns ----

export const campaignsApi = {
  list: () => api.get<Campaign[]>("/campaigns/"),
  get: (id: number) => api.get<Campaign>(`/campaigns/${id}`),
  summaries: () => api.get<CampaignSummaries>("/campaigns/summary"),
  summary: (id: number) => api.get<CampaignSummary>(`/campaigns/${id}/summary`),
  results: (id: number) => api.get<CampaignResults>(`/campaigns/${id}/results`),
  positionStats: (id: number) =>
    api.get<PositionStats[]>(`/campaigns/${id}/positions`),
  create: (c: CampaignInput) => api.post<Campaign>("/campaigns/", c),
  remove: (id: number) => api.delete<ApiMessage>(`/campaigns/${id}`),
  complete: (id: number) =>
    api.post<ApiMessage>(`/campaigns/${id}/complete`, {}),
  // Removes the personal data of a completed campaign for good.
  scrub: (id: number) => api.post<ApiMessage>(`/campaigns/${id}/scrub`, {}),
  exportPDF: (id: number, name: string) =>
    downloadFile(`/campaigns/${id}/export.pdf`, `${name}.pdf`),
  exportExcel: (id: number, name: string) =>
    downloadFile(`/campaigns/${id}/export.xlsx`, `${name}.xlsx`),
};

// A campaign refers to its template, landing page, sending profile and
// groups by name; the server looks them up among the caller's own objects.
export interface CampaignInput {
  name: string;
  template: { name: string };
  page: { name: string };
  smtp: { name: string };
  url: string;
  launch_date?: string;
  send_by_date?: string;
  groups: { name: string }[];
  scrub_on_complete?: boolean;
  auto_complete_after_days?: number;
  tags?: string[];
}

// ---- Recipient groups ----

export interface Target {
  email: string;
  first_name: string;
  last_name: string;
  position: string;
}

export interface Group {
  id: number;
  name: string;
  modified_date: string;
  targets: Target[];
  tags?: string[];
}

export const groupsApi = {
  list: () => api.get<Group[]>("/groups/"),
  create: (g: { name: string; targets: Target[]; tags?: string[] }) =>
    api.post<Group>("/groups/", g),
  update: (g: {
    id: number;
    name: string;
    targets: Target[];
    tags?: string[];
  }) => api.put<Group>(`/groups/${g.id}`, g),
  remove: (id: number) => api.delete<ApiMessage>(`/groups/${id}`),
};

// ---- Email templates and landing pages (the caller's own, editable copies) ----

export interface EmailTemplate {
  id: number;
  name: string;
  envelope_sender: string;
  subject: string;
  text: string;
  html: string;
  modified_date: string;
  // Sent back with every save, or the server drops them.
  attachments?: Attachment[];
  /** Left out of a save, the template keeps its tags. */
  tags?: string[];
}

export interface LandingPage {
  id: number;
  name: string;
  html: string;
  capture_credentials: boolean;
  capture_passwords: boolean;
  redirect_url: string;
  awareness_enabled: boolean;
  awareness_html: string;
  modified_date: string;
  tags?: string[];
}

/** A file attached to an email template; content is base64. */
export interface Attachment {
  content: string;
  type: string;
  name: string;
}

/** What the server says about a file before the template is saved (models.AttachmentInfo). */
export interface AttachmentInfo {
  name: string;
  size: number;
  allowed: boolean;
  message?: string;
  /** The file contains a picture or text linked to the attachment tracking address. */
  tracking: boolean;
  /** Only Office files can load a tracking picture or run a tracking macro. */
  tracking_possible: boolean;
  /** The file carries a VBA macro project. */
  macros: boolean;
}

export const attachmentsApi = {
  inspect: (a: Attachment) =>
    api.post<AttachmentInfo>("/attachments/inspect", a),
};

export const templatesApi = {
  list: () => api.get<EmailTemplate[]>("/templates/"),
  create: (t: Omit<EmailTemplate, "id" | "modified_date">) =>
    api.post<EmailTemplate>("/templates/", t),
  update: (t: Omit<EmailTemplate, "modified_date">) =>
    api.put<EmailTemplate>(`/templates/${t.id}`, t),
  remove: (id: number) => api.delete<ApiMessage>(`/templates/${id}`),
};

export const pagesApi = {
  list: () => api.get<LandingPage[]>("/pages/"),
  create: (p: Omit<LandingPage, "id" | "modified_date">) =>
    api.post<LandingPage>("/pages/", p),
  update: (p: Omit<LandingPage, "modified_date">) =>
    api.put<LandingPage>(`/pages/${p.id}`, p),
  remove: (id: number) => api.delete<ApiMessage>(`/pages/${id}`),
};

// ---- Connections: sending profiles (SMTP), reporting mailbox (IMAP), webhooks ----

export interface SendingProfile {
  id: number;
  interface_type: string;
  name: string;
  host: string;
  username?: string;
  password?: string;
  from_address: string;
  ignore_cert_errors: boolean;
  headers: { key: string; value: string }[];
  tags?: string[];
  modified_date?: string;
  /** Most emails per second; 0 = no limit. */
  send_rate: number;
  /** Comma-separated addresses that get a copy of every email. */
  cc: string;
}

export const smtpApi = {
  list: () => api.get<SendingProfile[]>("/smtp/"),
  create: (s: Omit<SendingProfile, "id">) =>
    api.post<SendingProfile>("/smtp/", s),
  update: (s: SendingProfile) => api.put<SendingProfile>(`/smtp/${s.id}`, s),
  remove: (id: number) => api.delete<ApiMessage>(`/smtp/${id}`),
  sendTest: (profile: Omit<SendingProfile, "id">, to: Target) =>
    api.post<ApiMessage>("/util/send_test_email", { smtp: profile, ...to }),
};

// The server encodes port and imap_freq as strings.
export interface ImapSettings {
  enabled: boolean;
  host: string;
  port: string;
  username: string;
  password: string;
  tls: boolean;
  ignore_cert_errors: boolean;
  folder: string;
  restrict_domain: string;
  delete_reported_campaign_email: boolean;
  imap_freq: string;
  last_login?: string;
  auth_type: "basic" | "oauth2";
  oauth_provider: "" | "microsoft" | "google";
  oauth_tenant_id: string;
  oauth_client_id: string;
  /** Write-only: never returned; empty keeps the stored secret. */
  oauth_client_secret?: string;
  oauth_client_secret_set?: boolean;
  oauth_connected?: boolean;
  consecutive_login_errors?: number;
  last_login_error?: string;
  non_campaign_emails_count?: number;
}

export const imapApi = {
  // The server keeps at most one mailbox per user and answers with a list.
  get: async () => (await api.get<ImapSettings[]>("/imap/"))[0] ?? null,
  save: (s: ImapSettings) => api.post<ApiMessage>("/imap/", s),
  // Answers 200 with success:false when the login fails.
  validate: (s: ImapSettings) => api.post<ApiMessage>("/imap/validate", s),
  // Starts the OAuth2 sign-in for the saved mailbox; the browser then goes to `url`.
  oauthAuthorize: () =>
    api.post<{ url: string; redirect_uri: string }>("/imap/oauth/authorize", {
      origin: window.location.origin,
    }),
  oauthDisconnect: () => api.post<ApiMessage>("/imap/oauth/disconnect", {}),
};

/** Where the OAuth2 provider sends the browser back to; to be registered there as redirect URI. */
export const imapOAuthRedirectUri = () =>
  `${window.location.origin}/api/imap/oauth/callback`;

export interface Webhook {
  id: number;
  name: string;
  url: string;
  secret: string;
  is_active: boolean;
}

export const webhooksApi = {
  list: () => api.get<Webhook[]>("/webhooks/"),
  create: (w: Omit<Webhook, "id">) => api.post<Webhook>("/webhooks/", w),
  update: (w: Webhook) => api.put<Webhook>(`/webhooks/${w.id}`, w),
  remove: (id: number) => api.delete<ApiMessage>(`/webhooks/${id}`),
  validate: (id: number) => api.post<ApiMessage>(`/webhooks/${id}/validate`),
};

// ---- Tags ----

export interface Tag {
  id: number;
  name: string;
  /** '' or '#rrggbb' */
  color: string;
  /** How many objects carry the tag. */
  count: number;
}

export const tagsApi = {
  list: () => api.get<Tag[]>("/tags/"),
  create: (t: { name: string; color: string }) => api.post<Tag>("/tags/", t),
  update: (t: { id: number; name: string; color: string }) =>
    api.put<Tag>(`/tags/${t.id}`, t),
  remove: (id: number) => api.delete<ApiMessage>(`/tags/${id}`),
  setForCampaign: (id: number, tags: string[]) =>
    api.put<{ tags: string[] }>(`/campaigns/${id}/tags`, { tags }),
};

// ---- Content packs: templates and pages as a file ----

export interface ContentPackImportResult {
  templates_imported: string[];
  pages_imported: string[];
  renamed: { original: string; new: string }[];
  errors: string[];
}

export const contentPacksApi = {
  /** Downloads a pack with the named templates, pages and built-in library entries. */
  export: (
    what: { templates?: number[]; pages?: number[]; library?: string[] },
    filename = "hookline-content-pack.json",
  ) => {
    const q = new URLSearchParams();
    if (what.templates?.length) q.set("templates", what.templates.join(","));
    if (what.pages?.length) q.set("pages", what.pages.join(","));
    if (what.library?.length) q.set("library", what.library.join(","));
    return downloadFile(`/content-packs/export?${q}`, filename);
  },
  import: (pack: unknown) =>
    api.post<ContentPackImportResult>("/content-packs/import", pack),
};

// ---- NIST Phish Scale ----

export type PremiseAlignment = "" | "high" | "medium" | "low";

export interface PhishScaleCue {
  key: string;
  category: string;
  name: string;
  hint: string;
}

export interface PhishScale {
  campaign_id: number;
  assessed: boolean;
  premise_alignment: PremiseAlignment;
  notes: string;
  cues: Record<string, number>;
  cue_count: number;
  cue_band: "" | "few" | "some" | "many";
  difficulty: string;
  difficulty_label: string;
  catalog: PhishScaleCue[];
}

export interface PhishScaleTrendEntry {
  campaign_id: number;
  name: string;
  launch_date: string;
  status: string;
  assessed: boolean;
  premise_alignment: PremiseAlignment;
  cue_count: number;
  difficulty: string;
  difficulty_label: string;
  stats: CampaignStats;
  /** Shares of the emails sent, in percent. */
  click_rate: number;
  submit_rate: number;
  report_rate: number;
}

export const phishScaleApi = {
  get: (campaignId: number) =>
    api.get<PhishScale>(`/campaigns/${campaignId}/phishscale`),
  save: (
    campaignId: number,
    input: {
      premise_alignment: PremiseAlignment;
      notes: string;
      cues: Record<string, number>;
    },
  ) => api.put<PhishScale>(`/campaigns/${campaignId}/phishscale`, input),
  trend: () => api.get<PhishScaleTrendEntry[]>("/reports/phish-scale"),
};

// ---- Cross-campaign recipient history ----

export const reportsApi = {
  recipientHistory: (email: string) =>
    api.get<RecipientHistoryEntry[]>(
      `/reports/recipient-history?email=${encodeURIComponent(email)}`,
    ),
};

// ---- Attack template library ----
// Read-only, built-in pretexts (see internal/library). Importing one
// copies it into a real, editable Template (+ Page, + awareness follow-up
// Template) owned by the current user — the library entry itself never
// changes.

export interface LibraryTemplate {
  key: string;
  category: string;
  name: string;
  description: string;
  difficulty: "low" | "medium" | "high";
  subject: string;
  envelope_sender_hint: string;
  email_text: string;
  email_html: string;
  has_landing_page: boolean;
  landing_page_html?: string;
  capture_credentials: boolean;
  capture_passwords: boolean;
  redirect_url?: string;
  follow_up_email_html?: string;
  osint_tips: string[];
  pretext_notes: string;
  awareness_title: string;
  awareness_red_flags: string[];
  // The "this was a simulation" page an import generates for the landing page.
  awareness_page_html?: string;
}

export interface LibraryImportResult {
  success: boolean;
  message: string;
  template_id?: number;
  template_name?: string;
  page_id?: number;
  page_name?: string;
  follow_up_template_id?: number;
  follow_up_template_name?: string;
}

export const libraryApi = {
  list: () => api.get<LibraryTemplate[]>("/library/"),
  get: (key: string) => api.get<LibraryTemplate>(`/library/${key}`),
  // part 'email': the email and its follow-up; 'page': the landing page;
  // omitted: everything the entry has.
  import: (key: string, part?: "email" | "page") =>
    api.post<LibraryImportResult>(
      `/library/${key}/import${part ? `?part=${part}` : ""}`,
    ),
};
