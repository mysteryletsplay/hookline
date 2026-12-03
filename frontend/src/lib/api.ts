// HookLine API client.
//
// Auth model: the backend's /api/ routes are protected by RequireAPIKey,
// which accepts either `?api_key=` or `Authorization: Bearer <key>`
// (internal/middleware/middleware.go). The one exception is POST /api/login
// (internal/controllers/api/login.go), which exchanges a username+password
// for that API key and requires no prior auth — that's the only call this
// client makes without the Authorization header attached.

const API_BASE = import.meta.env.VITE_API_BASE ?? '/api'
const STORAGE_KEY = 'hookline_api_key'

export class ApiError extends Error {
  status: number
  // Set by POST /api/login when the credentials were right but the account
  // has to choose a new password before it gets an API key.
  passwordChangeRequired: boolean
  constructor(message: string, status: number, passwordChangeRequired = false) {
    super(message)
    this.status = status
    this.passwordChangeRequired = passwordChangeRequired
  }
}

// sessionStorage, not localStorage: the key is a full-access credential, so
// it should not outlive the tab.
export function getStoredApiKey(): string | null {
  return sessionStorage.getItem(STORAGE_KEY)
}

export function setStoredApiKey(key: string | null): void {
  if (key) {
    sessionStorage.setItem(STORAGE_KEY, key)
  } else {
    sessionStorage.removeItem(STORAGE_KEY)
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const apiKey = getStoredApiKey()
  const headers = new Headers(options.headers)
  headers.set('Content-Type', 'application/json')
  if (apiKey) {
    headers.set('Authorization', `Bearer ${apiKey}`)
  }
  const res = await fetch(`${API_BASE}${path}`, { ...options, headers })
  const text = await res.text()
  const data = text ? JSON.parse(text) : null
  if (!res.ok) {
    const message = data?.message || data?.Message || `Request failed with status ${res.status}`
    throw new ApiError(message, res.status, data?.password_change_required === true)
  }
  return data as T
}

export const api = {
  get: <T>(path: string) => request<T>(path, { method: 'GET' }),
  post: <T>(path: string, body?: unknown) =>
    request<T>(path, { method: 'POST', body: body !== undefined ? JSON.stringify(body) : undefined }),
  put: <T>(path: string, body?: unknown) =>
    request<T>(path, { method: 'PUT', body: body !== undefined ? JSON.stringify(body) : undefined }),
  delete: <T>(path: string) => request<T>(path, { method: 'DELETE' }),
}

// Downloads a binary response (PDF/Excel exports) and saves it via the
// browser, going through fetch (rather than a plain <a href>) so the
// Authorization header carrying the API key is actually sent.
export async function downloadFile(path: string, filename: string): Promise<void> {
  const apiKey = getStoredApiKey()
  const headers = new Headers()
  if (apiKey) {
    headers.set('Authorization', `Bearer ${apiKey}`)
  }
  const res = await fetch(`${API_BASE}${path}`, { headers })
  if (!res.ok) {
    throw new ApiError(`Download failed with status ${res.status}`, res.status)
  }
  const blob = await res.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

// ---- Domain types (mirroring the Go JSON tags) ----

export interface Role {
  slug: string
  name: string
  description: string
}

export interface ApiMessage {
  success: boolean
  message: string
}

export interface Organization {
  id: number
  name: string
  slug: string
  created_date: string
  modified_date: string
}

export interface User {
  id: number
  username: string
  // Only filled in for the signed-in account itself; empty for every other user.
  api_key: string
  role: Role
  organization?: Organization
  organization_id: number
  password_change_required: boolean
  account_locked: boolean
  last_login: string
}

export interface Campaign {
  id: number
  name: string
  created_date: string
  launch_date: string
  send_by_date?: string
  completed_date?: string
  status: string
  template: { name: string }
  page: { name: string }
  results: unknown[]
  groups: unknown[]
}

// ---- Campaign reporting & analytics ----
// Mirrors models.CampaignStats / CampaignSummary / Result / Event /
// PositionStats / RecipientHistoryEntry (internal/models/campaign.go,
// result.go, campaign_reports.go).

export interface CampaignStats {
  total: number
  sent: number
  opened: number
  clicked: number
  submitted_data: number
  email_reported: number
  error: number
}

export interface CampaignSummary {
  id: number
  created_date: string
  launch_date: string
  send_by_date?: string
  completed_date?: string
  status: string
  name: string
  stats: CampaignStats
}

export interface CampaignSummaries {
  total: number
  campaigns: CampaignSummary[]
}

export interface Result {
  id: string
  status: string
  ip: string
  latitude: number
  longitude: number
  send_date: string
  reported: boolean
  modified_date: string
  email: string
  first_name: string
  last_name: string
  position: string
}

export interface CampaignEvent {
  campaign_id: number
  email: string
  time: string
  message: string
  details: string
}

export interface CampaignResults {
  id: number
  name: string
  status: string
  results: Result[]
  timeline: CampaignEvent[]
}

export interface PositionStats {
  position: string
  stats: CampaignStats
}

export interface RecipientHistoryEntry {
  campaign_id: number
  campaign_name: string
  status: string
  reported: boolean
  send_date: string
  modified_date: string
}

// ---- Auth ----

export interface LoginResponse {
  success: boolean
  message: string
  api_key?: string
  password_change_required?: boolean
  user?: User
}

// newPassword is only sent when the server asked for it (ApiError with
// passwordChangeRequired set): the account then gets the new password and
// its API key in one step.
export async function login(username: string, password: string, newPassword?: string): Promise<User> {
  const res = await request<LoginResponse>('/login', {
    method: 'POST',
    body: JSON.stringify({ username, password, new_password: newPassword }),
  })
  if (!res.success || !res.api_key || !res.user) {
    throw new ApiError(res.message || 'Login failed', 401)
  }
  setStoredApiKey(res.api_key)
  return res.user
}

export function logout(): void {
  setStoredApiKey(null)
}

// ---- Organizations ----

export const organizationsApi = {
  list: () => api.get<Organization[]>('/organizations/'),
  get: (id: number) => api.get<Organization>(`/organizations/${id}`),
  current: () => api.get<Organization>('/organizations/me'),
  create: (org: Partial<Organization>) => api.post<Organization>('/organizations/', org),
  update: (id: number, org: Partial<Organization>) => api.put<Organization>(`/organizations/${id}`, org),
  remove: (id: number) => api.delete<ApiMessage>(`/organizations/${id}`),
}

// ---- Users ----

// What POST /users/ and PUT /users/{id} accept. On update the server takes
// every field as the new value, so always send the full set; an empty
// password leaves the stored one unchanged.
export interface UserInput {
  username: string
  password?: string
  role: string
  organization_id?: number
  password_change_required: boolean
  account_locked: boolean
}

export const usersApi = {
  list: () => api.get<User[]>('/users/'),
  get: (id: number) => api.get<User>(`/users/${id}`),
  create: (u: UserInput) => api.post<User>('/users/', u),
  update: (id: number, u: UserInput) => api.put<User>(`/users/${id}`, u),
  remove: (id: number) => api.delete<ApiMessage>(`/users/${id}`),
}

export const ROLES: { slug: string; name: string; description: string }[] = [
  { slug: 'user', name: 'User', description: 'Runs campaigns with their own templates and groups' },
  { slug: 'admin', name: 'Org Admin', description: 'Also manages the users of their organization' },
  { slug: 'super_admin', name: 'Super Admin', description: 'Manages every organization' },
]

// ---- Account ----

export const accountApi = {
  // Replaces the signed-in account's API key; the old one stops working.
  resetApiKey: async () => {
    const res = await api.post<ApiMessage & { data: string }>('/reset')
    setStoredApiKey(res.data)
    return res.data
  },
}

// ---- Campaigns ----

export const campaignsApi = {
  list: () => api.get<Campaign[]>('/campaigns/'),
  get: (id: number) => api.get<Campaign>(`/campaigns/${id}`),
  summaries: () => api.get<CampaignSummaries>('/campaigns/summary'),
  summary: (id: number) => api.get<CampaignSummary>(`/campaigns/${id}/summary`),
  results: (id: number) => api.get<CampaignResults>(`/campaigns/${id}/results`),
  positionStats: (id: number) => api.get<PositionStats[]>(`/campaigns/${id}/positions`),
  create: (c: CampaignInput) => api.post<Campaign>('/campaigns/', c),
  remove: (id: number) => api.delete<ApiMessage>(`/campaigns/${id}`),
  complete: (id: number) => api.get<ApiMessage>(`/campaigns/${id}/complete`),
  exportPDF: (id: number, name: string) => downloadFile(`/campaigns/${id}/export.pdf`, `${name}.pdf`),
  exportExcel: (id: number, name: string) => downloadFile(`/campaigns/${id}/export.xlsx`, `${name}.xlsx`),
}

// A campaign refers to its template, landing page, sending profile and
// groups by name; the server looks them up among the caller's own objects.
export interface CampaignInput {
  name: string
  template: { name: string }
  page: { name: string }
  smtp: { name: string }
  url: string
  launch_date?: string
  send_by_date?: string
  groups: { name: string }[]
}

// ---- Recipient groups ----

export interface Target {
  email: string
  first_name: string
  last_name: string
  position: string
}

export interface Group {
  id: number
  name: string
  modified_date: string
  targets: Target[]
}

export const groupsApi = {
  list: () => api.get<Group[]>('/groups/'),
  create: (g: { name: string; targets: Target[] }) => api.post<Group>('/groups/', g),
  update: (g: { id: number; name: string; targets: Target[] }) => api.put<Group>(`/groups/${g.id}`, g),
  remove: (id: number) => api.delete<ApiMessage>(`/groups/${id}`),
}

// ---- Email templates and landing pages (the caller's own, editable copies) ----

export interface EmailTemplate {
  id: number
  name: string
  envelope_sender: string
  subject: string
  text: string
  html: string
  modified_date: string
  // Sent back unchanged when a template is saved, or the server drops them.
  attachments?: { content: string; type: string; name: string }[]
}

export interface LandingPage {
  id: number
  name: string
  html: string
  capture_credentials: boolean
  capture_passwords: boolean
  redirect_url: string
  awareness_enabled: boolean
  awareness_html: string
  modified_date: string
}

export const templatesApi = {
  list: () => api.get<EmailTemplate[]>('/templates/'),
  create: (t: Omit<EmailTemplate, 'id' | 'modified_date'>) => api.post<EmailTemplate>('/templates/', t),
  update: (t: Omit<EmailTemplate, 'modified_date'>) => api.put<EmailTemplate>(`/templates/${t.id}`, t),
  remove: (id: number) => api.delete<ApiMessage>(`/templates/${id}`),
}

export const pagesApi = {
  list: () => api.get<LandingPage[]>('/pages/'),
  create: (p: Omit<LandingPage, 'id' | 'modified_date'>) => api.post<LandingPage>('/pages/', p),
  update: (p: Omit<LandingPage, 'modified_date'>) => api.put<LandingPage>(`/pages/${p.id}`, p),
  remove: (id: number) => api.delete<ApiMessage>(`/pages/${id}`),
}

// ---- Connections: sending profiles (SMTP), reporting mailbox (IMAP), webhooks ----

export interface SendingProfile {
  id: number
  interface_type: string
  name: string
  host: string
  username?: string
  password?: string
  from_address: string
  ignore_cert_errors: boolean
  headers: { key: string; value: string }[]
  modified_date?: string
}

export const smtpApi = {
  list: () => api.get<SendingProfile[]>('/smtp/'),
  create: (s: Omit<SendingProfile, 'id'>) => api.post<SendingProfile>('/smtp/', s),
  update: (s: SendingProfile) => api.put<SendingProfile>(`/smtp/${s.id}`, s),
  remove: (id: number) => api.delete<ApiMessage>(`/smtp/${id}`),
  sendTest: (profile: Omit<SendingProfile, 'id'>, to: Target) =>
    api.post<ApiMessage>('/util/send_test_email', { smtp: profile, ...to }),
}

// The server encodes port and imap_freq as strings.
export interface ImapSettings {
  enabled: boolean
  host: string
  port: string
  username: string
  password: string
  tls: boolean
  ignore_cert_errors: boolean
  folder: string
  restrict_domain: string
  delete_reported_campaign_email: boolean
  imap_freq: string
  last_login?: string
}

export const imapApi = {
  // The server keeps at most one mailbox per user and answers with a list.
  get: async () => (await api.get<ImapSettings[]>('/imap/'))[0] ?? null,
  save: (s: ImapSettings) => api.post<ApiMessage>('/imap/', s),
  // Answers 200 with success:false when the login fails.
  validate: (s: ImapSettings) => api.post<ApiMessage>('/imap/validate', s),
}

export interface Webhook {
  id: number
  name: string
  url: string
  secret: string
  is_active: boolean
}

export const webhooksApi = {
  list: () => api.get<Webhook[]>('/webhooks/'),
  create: (w: Omit<Webhook, 'id'>) => api.post<Webhook>('/webhooks/', w),
  update: (w: Webhook) => api.put<Webhook>(`/webhooks/${w.id}`, w),
  remove: (id: number) => api.delete<ApiMessage>(`/webhooks/${id}`),
  validate: (id: number) => api.post<ApiMessage>(`/webhooks/${id}/validate`),
}

// ---- Cross-campaign recipient history ----

export const reportsApi = {
  recipientHistory: (email: string) =>
    api.get<RecipientHistoryEntry[]>(`/reports/recipient-history?email=${encodeURIComponent(email)}`),
}

// ---- Attack template library ----
// Read-only, built-in pretexts (see internal/library). Importing one
// copies it into a real, editable Template (+ Page, + awareness follow-up
// Template) owned by the current user — the library entry itself never
// changes.

export interface LibraryTemplate {
  key: string
  category: string
  name: string
  description: string
  difficulty: 'low' | 'medium' | 'high'
  subject: string
  envelope_sender_hint: string
  email_text: string
  email_html: string
  has_landing_page: boolean
  landing_page_html?: string
  capture_credentials: boolean
  capture_passwords: boolean
  redirect_url?: string
  follow_up_email_html?: string
  osint_tips: string[]
  pretext_notes: string
  awareness_title: string
  awareness_red_flags: string[]
  // The "this was a simulation" page an import generates for the landing page.
  awareness_page_html?: string
}

export interface LibraryImportResult {
  success: boolean
  message: string
  template_id?: number
  template_name?: string
  page_id?: number
  page_name?: string
  follow_up_template_id?: number
  follow_up_template_name?: string
}

export const libraryApi = {
  list: () => api.get<LibraryTemplate[]>('/library/'),
  get: (key: string) => api.get<LibraryTemplate>(`/library/${key}`),
  // part 'email': the email and its follow-up; 'page': the landing page;
  // omitted: everything the entry has.
  import: (key: string, part?: 'email' | 'page') =>
    api.post<LibraryImportResult>(`/library/${key}/import${part ? `?part=${part}` : ''}`),
}
