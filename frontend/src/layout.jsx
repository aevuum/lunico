import { StrictMode, Suspense, lazy } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import './main.css'
import MainPage from './pages/main/page.jsx'
import Footer from './components/Footer.jsx'
import ReservationProvider from './components/ReservationProvider.jsx'

const LoginPage = lazy(() => import('./pages/admin/LoginPage.jsx'))
const AdminLayout = lazy(() => import('./pages/admin/AdminLayout.jsx'))
const RequireAuth = lazy(() => import('./pages/admin/RequireAuth.jsx'))
const ReservationsPage = lazy(() => import('./pages/admin/ReservationsPage.jsx'))
const MenuAdminPage = lazy(() => import('./pages/admin/MenuAdminPage.jsx'))

const adminFallback = <div className="min-h-screen bg-[#0b0b0b]" />

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <BrowserRouter>
      <Suspense fallback={adminFallback}>
        <Routes>
          <Route
            path="/"
            element={
              <ReservationProvider>
                <MainPage />
                <Footer />
              </ReservationProvider>
            }
          />
          <Route path="/admin/login" element={<LoginPage />} />
          <Route
            path="/admin"
            element={
              <RequireAuth>
                <AdminLayout />
              </RequireAuth>
            }
          >
            <Route index element={<ReservationsPage />} />
            <Route path="menu" element={<MenuAdminPage />} />
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </Suspense>
    </BrowserRouter>
  </StrictMode>,
)
