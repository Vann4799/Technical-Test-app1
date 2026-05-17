import { Navigate, Route, Routes } from 'react-router-dom'
import { AppShell } from './layouts/AppShell'
import { AIAgentPage } from './pages/AIAgentPage'
import { DashboardPage } from './pages/DashboardPage'
import { JurusanFormPage } from './pages/JurusanFormPage'
import { JurusanListPage } from './pages/JurusanListPage'
import { MahasiswaFormPage } from './pages/MahasiswaFormPage'
import { MahasiswaListPage } from './pages/MahasiswaListPage'
import { NotFoundPage } from './pages/NotFoundPage'

export default function App() {
  return (
    <Routes>
      <Route element={<AppShell />}>
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/ai-agent" element={<AIAgentPage />} />
        <Route path="/jurusan" element={<JurusanListPage />} />
        <Route path="/jurusan/create" element={<JurusanFormPage />} />
        <Route path="/jurusan/edit/:id" element={<JurusanFormPage />} />
        <Route path="/mahasiswa" element={<MahasiswaListPage />} />
        <Route path="/mahasiswa/create" element={<MahasiswaFormPage />} />
        <Route path="/mahasiswa/edit/:id" element={<MahasiswaFormPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  )
}
