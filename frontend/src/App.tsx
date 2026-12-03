import { BrowserRouter, Route, Routes } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import { RequireAuth, RequireOrgAdmin, RequireSuperAdmin } from './components/ProtectedRoute'
import Layout from './components/Layout'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import Campaigns from './pages/Campaigns'
import CampaignDetail from './pages/CampaignDetail'
import Library from './pages/Library'
import Users from './pages/Users'
import Organizations from './pages/Organizations'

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
