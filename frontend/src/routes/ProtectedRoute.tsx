import { Navigate, Outlet } from 'react-router-dom';
import { LoadingState } from '../components/StateViews';
import { useAuth } from '../context/AuthContext';
import type { UserRole } from '../types/domain';

interface ProtectedRouteProps {
  allowedRoles?: UserRole[];
}

export function ProtectedRoute({ allowedRoles }: ProtectedRouteProps) {
  const { user, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div style={{ maxWidth: '520px', margin: '80px auto', padding: '16px' }}>
        <LoadingState message="Memulihkan sesi pengguna..." rows={3} />
      </div>
    );
  }

  if (!user) {
    return <Navigate to="/login" replace />;
  }

  if (allowedRoles && !allowedRoles.includes(user.role)) {
    return <Navigate to="/" replace />;
  }

  return <Outlet />;
}
