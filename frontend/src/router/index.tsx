import { Navigate, Route, Routes } from 'react-router-dom'
import AppLayout from '@/layouts/AppLayout'
import LoginPage from '@/pages/LoginPage'
import PlaceholderPage from '@/pages/PlaceholderPage'
import SystemUsersPage from '@/pages/SystemUsersPage'
import UsersPage from '@/pages/UsersPage'
import RequireAdmin from './RequireAdmin'

export default function AppRouter() {
  return <Routes>
    <Route path="/login" element={<LoginPage />} />
    <Route element={<RequireAdmin />}>
      <Route element={<AppLayout />}>
        <Route index element={<Navigate to="/users" replace />} />
        <Route path="/users" element={<UsersPage />} />
        <Route path="/system-users" element={<SystemUsersPage />} />
        <Route path="/team" element={<Navigate to="/system-users" replace />} />
        <Route path="/profile" element={<PlaceholderPage description="个人资料和账号安全设置将在这里展开。" />} />
        <Route path="/settings" element={<Navigate to="/users" replace />} />
        <Route path="/settings/*" element={<Navigate to="/users" replace />} />
      </Route>
    </Route>
    <Route path="*" element={<Navigate to="/" replace />} />
  </Routes>
}
