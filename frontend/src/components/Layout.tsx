import { useState, type ReactNode } from 'react';
import {
  Award,
  BookOpen,
  CalendarClock,
  ClipboardCheck,
  ClipboardList,
  GraduationCap,
  LayoutDashboard,
  LogOut,
  Menu,
  UserCheck,
  UserCog,
  Users,
  X,
} from 'lucide-react';
import { NavLink, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { useTahunAkademikList } from '../hooks/useLevel1';
import type { UserRole } from '../types/domain';

interface LayoutProps {
  title: string;
  subtitle?: string;
  children: ReactNode;
}

interface NavItem {
  to: string;
  label: string;
  icon: typeof LayoutDashboard;
  end: boolean;
  roles: UserRole[];
}

const NAV_ITEMS: NavItem[] = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard, end: true, roles: ['admin_akademik', 'dosen', 'mahasiswa'] },
  { to: '/mahasiswa', label: 'Master Mahasiswa', icon: Users, end: false, roles: ['admin_akademik'] },
  { to: '/blok', label: 'Kurikulum & Blok', icon: BookOpen, end: false, roles: ['admin_akademik'] },
  { to: '/dosen', label: 'Master Dosen', icon: UserCheck, end: false, roles: ['admin_akademik'] },
  { to: '/blok-dosen', label: 'Penugasan Blok', icon: UserCog, end: false, roles: ['admin_akademik', 'dosen'] },
  { to: '/penilaian', label: 'Penilaian Blok', icon: ClipboardCheck, end: false, roles: ['admin_akademik', 'dosen'] },
  { to: '/krs', label: 'KRS Blok', icon: ClipboardList, end: false, roles: ['mahasiswa', 'admin_akademik'] },
  { to: '/transkrip', label: 'Transkrip & IPK', icon: Award, end: false, roles: ['mahasiswa', 'admin_akademik'] },
  { to: '/koas', label: 'Rotasi Koas', icon: CalendarClock, end: false, roles: ['admin_akademik', 'dosen', 'mahasiswa'] },
];

const ROLE_LABEL: Record<UserRole, string> = {
  admin_akademik: 'Admin Akademik',
  dosen: 'Dosen',
  mahasiswa: 'Mahasiswa',
};

export function Layout({ title, subtitle, children }: LayoutProps) {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const { data: activeYearData } = useTahunAkademikList({ is_aktif: true, limit: 1 });
  const activeYear = activeYearData?.items[0];

  const visibleNav = NAV_ITEMS.filter((item) => (user ? item.roles.includes(user.role) : false));

  const handleLogout = async () => {
    await logout();
    navigate('/login', { replace: true });
  };

  return (
    <div className="app-shell">
      <aside className={`sidebar ${sidebarOpen ? 'open' : ''}`}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0 6px' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
            <GraduationCap size={28} color="#F2C65C" />
            <div>
              <div style={{ fontSize: '15px', fontWeight: 700, lineHeight: 1.2 }}>
                SIAKAD Kedokteran
              </div>
              <div style={{ fontSize: '11px', color: '#BFDBFE' }}>
                Program Studi Kedokteran
              </div>
            </div>
          </div>
          <button
            type="button"
            aria-label="Tutup menu"
            className="mobile-menu-btn btn btn-sm"
            style={{ background: 'transparent', color: '#FFFFFF', padding: '4px' }}
            onClick={() => setSidebarOpen(false)}
          >
            <X size={18} />
          </button>
        </div>

        <nav className="sidebar-nav" aria-label="Navigasi Utama">
          {visibleNav.map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}
                onClick={() => setSidebarOpen(false)}
              >
                <Icon size={18} />
                <span>{item.label}</span>
              </NavLink>
            );
          })}
        </nav>

        <div
          style={{
            borderTop: '1px solid rgba(255,255,255,0.18)',
            paddingTop: '14px',
            marginTop: '16px',
            fontSize: '12px',
            color: '#DBEAFE',
            display: 'flex',
            flexDirection: 'column',
            gap: '10px',
          }}
        >
          <div>
            <div style={{ fontWeight: 700, color: '#FFFFFF' }}>{user?.nama ?? '-'}</div>
            <div style={{ fontWeight: 600, color: '#F2C65C', marginTop: '2px' }}>
              {user ? ROLE_LABEL[user.role] : '-'}
            </div>
          </div>
          <button
            type="button"
            className="btn btn-sm"
            style={{
              backgroundColor: 'rgba(255,255,255,0.12)',
              color: '#FFFFFF',
              justifyContent: 'flex-start',
            }}
            onClick={() => {
              void handleLogout();
            }}
          >
            <LogOut size={15} />
            Keluar
          </button>
        </div>
      </aside>

      <div className="main-area">
        <header className="top-header">
          <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
            <button
              type="button"
              aria-label="Buka navigasi"
              className="btn btn-secondary btn-sm mobile-menu-btn"
              onClick={() => setSidebarOpen(true)}
            >
              <Menu size={18} />
            </button>
            <div>
              <h1 style={{ margin: 0, fontSize: '20px', fontWeight: 700 }}>{title}</h1>
              {subtitle && (
                <p style={{ margin: 0, fontSize: '13px', color: 'var(--color-text-secondary)' }}>
                  {subtitle}
                </p>
              )}
            </div>
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
            {activeYear && (
              <span
                style={{
                  padding: '6px 12px',
                  borderRadius: '8px',
                  backgroundColor: 'var(--color-primary-light)',
                  color: 'var(--color-primary)',
                  fontSize: '13px',
                  fontWeight: 600,
                }}
              >
                TA Aktif: {activeYear.kode} (Sem {activeYear.semester})
              </span>
            )}
          </div>
        </header>

        <main className="content-container">{children}</main>
      </div>
    </div>
  );
}
