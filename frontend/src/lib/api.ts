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
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

export function getStoredApiKey(): string | null {
  return localStorage.getItem(STORAGE_KEY)
}

export function setStoredApiKey(key: string | null): void {
  if (key) {
    localStorage.setItem(STORAGE_KEY, key)
  } else {
    localStorage.removeItem(STORAGE_KEY)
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
    throw new ApiError(message, res.status)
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
  user?: User
}

export async function login(username: string, password: string): Promise<User> {
  const res = await request<LoginResponse>('/login', { method: 'POST', body: JSON.stringify({ username, password }) })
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
  remove: (id: number) => api.delete<{ success: boolean; message: string }>(`/organizations/${id}`),
}

// ---- Users ----

export const usersApi = {
  list: () => api.get<User[]>('/users/'),
  get: (id: number) => api.get<User>(`/users/${id}`),
}

// ---- Campaigns ----

export const campaignsApi = {
  list: () => api.get<Campaign[]>('/campaigns/'),
  get: (id: number) => api.get<Campaign>(`/campaigns/${id}`),
  summaries: () => api.get<CampaignSummaries>('/campaigns/summary'),
  summary: (id: number) => api.get<CampaignSummary>(`/campaigns/${id}/summary`),
  results: (id: number) => api.get<CampaignResults>(`/campaigns/${id}/results`),
  positionStats: (id: number) => api.get<PositionStats[]>(`/campaigns/${id}/positions`),
  exportPDF: (id: number, name: string) => downloadFile(`/campaigns/${id}/export.pdf`, `${name}.pdf`),
  exportExcel: (id: number, name: string) => downloadFile(`/campaigns/${id}/export.xlsx`, `${name}.xlsx`),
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
}

export interface LibraryImportResult {
  success: boolean
  message: string
  template_id: number
  template_name: string
  page_id?: number
  page_name?: string
  follow_up_template_id?: number
  follow_up_template_name?: string
}

export const libraryApi = {
  list: () => api.get<LibraryTemplate[]>('/library/'),
  get: (key: string) => api.get<LibraryTemplate>(`/library/${key}`),
  import: (key: string) => api.post<LibraryImportResult>(`/library/${key}/import`),
}
