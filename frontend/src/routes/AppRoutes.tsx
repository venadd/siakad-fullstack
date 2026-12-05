import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { BlokPage } from '../features/blok/BlokPage';
import { DashboardPage } from '../features/dashboard/DashboardPage';
import { DosenPage } from '../features/dosen/DosenPage';
import { MahasiswaPage } from '../features/mahasiswa/MahasiswaPage';

export function AppRoutes() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<DashboardPage />} />
        <Route path="/mahasiswa" element={<MahasiswaPage />} />
        <Route path="/blok" element={<BlokPage />} />
        <Route path="/dosen" element={<DosenPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
