import { lazy } from 'react'
import { BrowserRouter, Route, Routes } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import { RequireAuth, RequireOrgAdmin, RequireSuperAdmin } from './components/ProtectedRoute'
import Layout from './components/Layout'
import Login from './pages/Login'

// Each page is its own chunk, so the login screen does not have to download
// the charting library that only Dashboard and CampaignDetail use.
const Dashboard = lazy(() => import('./pages/Dashboard'))
const Campaigns = lazy(() => import('./pages/Campaigns'))
const CampaignDetail = lazy(() => import('./pages/CampaignDetail'))
const Library = lazy(() => import('./pages/Library'))
const Users = lazy(() => import('./pages/Users'))
const Organizations = lazy(() => import('./pages/Organizations'))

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
            <Route index element={<Dashboard />} />
            <Route path="campaigns" element={<Campaigns />} />
            <Route path="campaigns/:id" element={<CampaignDetail />} />
            <Route path="library" element={<Library />} />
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
