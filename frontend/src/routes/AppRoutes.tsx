import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { FoundationOverview } from '../features/dashboard/FoundationOverview';

export function AppRoutes() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<FoundationOverview />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
