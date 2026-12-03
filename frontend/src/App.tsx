import { lazy } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import { RequireAuth, RequireOrgAdmin, RequireSuperAdmin } from './components/ProtectedRoute'
import Layout from './components/Layout'
import { useAuth } from './context/useAuth'
import Login from './pages/Login'

// Each page is its own chunk, so the login screen does not have to download
// the charting library that only Dashboard and CampaignDetail use.
const Dashboard = lazy(() => import('./pages/Dashboard'))
const Campaigns = lazy(() => import('./pages/Campaigns'))
const CampaignDetail = lazy(() => import('./pages/CampaignDetail'))
const Emails = lazy(() => import('./pages/Emails'))
const LandingPages = lazy(() => import('./pages/LandingPages'))
const Recipients = lazy(() => import('./pages/Recipients'))
const Settings = lazy(() => import('./pages/Settings'))
const Guide = lazy(() => import('./pages/Guide'))
const ApiDocs = lazy(() => import('./pages/ApiDocs'))
const Users = lazy(() => import('./pages/Users'))
const Organizations = lazy(() => import('./pages/Organizations'))
const Overview = lazy(() => import('./pages/Overview'))
const Training = lazy(() => import('./pages/Training'))

// A Super Admin starts on the overview of all organizations and reaches a
// dashboard by opening one of them; everyone else has just their own.
function Home() {
  const { isSuperAdmin, activeOrg } = useAuth()
  if (isSuperAdmin && !activeOrg) return <Navigate to="/overview" replace />
  return <Dashboard />
}

export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<Login />} />
          <Route
            path="/"
            element={
              <RequireAuth>
                <Layout />
              </RequireAuth>
            }
          >
            <Route index element={<Home />} />
            <Route path="training" element={<Training />} />
            <Route
              path="overview"
              element={
                <RequireSuperAdmin>
                  <Overview />
                </RequireSuperAdmin>
              }
            />
            <Route path="campaigns" element={<Campaigns />} />
            <Route path="campaigns/:id" element={<CampaignDetail />} />
            <Route path="recipients" element={<Recipients />} />
            <Route path="emails" element={<Emails />} />
            <Route path="landing-pages" element={<LandingPages />} />
            {/* The former combined page. */}
            <Route path="library" element={<Navigate to="/emails" replace />} />
            <Route path="settings" element={<Settings />} />
            <Route path="docs/guide" element={<Guide />} />
            <Route path="docs/api" element={<ApiDocs />} />
            <Route
              path="users"
              element={
                <RequireOrgAdmin>
                  <Users />
                </RequireOrgAdmin>
              }
            />
            <Route
              path="organizations"
              element={
                <RequireSuperAdmin>
                  <Organizations />
                </RequireSuperAdmin>
              }
            />
          </Route>
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  )
}
