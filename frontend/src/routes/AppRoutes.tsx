import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { LoginPage } from '../features/auth/LoginPage';
import { BlokDosenPage } from '../features/blok/BlokDosenPage';
import { BlokPage } from '../features/blok/BlokPage';
import { DashboardPage } from '../features/dashboard/DashboardPage';
import { DosenPage } from '../features/dosen/DosenPage';
import { KrsBlokPage } from '../features/krs/KrsBlokPage';
import { MahasiswaPage } from '../features/mahasiswa/MahasiswaPage';
import { ProtectedRoute } from './ProtectedRoute';

export function AppRoutes() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />

        <Route element={<ProtectedRoute />}>
          <Route path="/" element={<DashboardPage />} />
        </Route>

        <Route element={<ProtectedRoute allowedRoles={['admin_akademik']} />}>
          <Route path="/mahasiswa" element={<MahasiswaPage />} />
          <Route path="/blok" element={<BlokPage />} />
          <Route path="/dosen" element={<DosenPage />} />
        </Route>

        <Route element={<ProtectedRoute allowedRoles={['admin_akademik', 'dosen']} />}>
          <Route path="/blok-dosen" element={<BlokDosenPage />} />
        </Route>

        <Route element={<ProtectedRoute allowedRoles={['mahasiswa', 'admin_akademik']} />}>
          <Route path="/krs" element={<KrsBlokPage />} />
        </Route>

        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
