import { BookOpen, Calendar, Server, UserCheck, Users } from 'lucide-react';
import { Link } from 'react-router-dom';
import { Layout } from '../../components/Layout';
import { EmptyState, ErrorState, LoadingState } from '../../components/StateViews';
import { useHealth } from '../../hooks/useHealth';
import {
  useBlokList,
  useDosenList,
  useMahasiswaList,
  useTahunAkademikList,
} from '../../hooks/useLevel1';

export function DashboardPage() {
  const health = useHealth();
  const mahasiswa = useMahasiswaList({ page: 1, limit: 1 });
  const dosen = useDosenList({ page: 1, limit: 1 });
  const blok = useBlokList({ page: 1, limit: 1 });
  const tahunAkademik = useTahunAkademikList({ is_aktif: true, limit: 1 });

  const isLoading =
    health.isLoading ||
    mahasiswa.isLoading ||
    dosen.isLoading ||
    blok.isLoading ||
    tahunAkademik.isLoading;

  const isError =
    health.isError ||
    mahasiswa.isError ||
    dosen.isError ||
    blok.isError ||
    tahunAkademik.isError;

  const refetchAll = () => {
    void health.refetch();
    void mahasiswa.refetch();
    void dosen.refetch();
    void blok.refetch();
    void tahunAkademik.refetch();
  };

  const activeTA = tahunAkademik.data?.items[0];

  return (
    <Layout
      title="Dashboard Akademik"
      subtitle="Ringkasan Master Data Program Studi Kedokteran (Level 1)"
    >
      {isLoading && <LoadingState message="Memuat statistik akademik..." rows={3} />}

      {isError && (
        <ErrorState
          message="Gagal memuat data ringkasan dari backend API."
          onRetry={refetchAll}
        />
      )}

      {!isLoading && !isError && !health.data && (
        <EmptyState
          title="Data Dashboard Belum Tersedia"
          description="Belum ada respons dari layanan backend."
        />
      )}

      {!isLoading && !isError && health.data && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
          <div
            style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))',
              gap: '16px',
            }}
          >
            <div className="card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)', fontWeight: 500 }}>
                  Total Mahasiswa
                </span>
                <Users size={20} color="#234B87" />
              </div>
              <div className="tabular-nums" style={{ fontSize: '28px', fontWeight: 700, marginTop: '8px' }}>
                {mahasiswa.data?.total_items ?? 0}
              </div>
              <Link to="/mahasiswa" style={{ fontSize: '13px', color: 'var(--color-primary)', textDecoration: 'none', fontWeight: 500 }}>
                Kelola Mahasiswa →
              </Link>
            </div>

            <div className="card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)', fontWeight: 500 }}>
                  Total Blok Kurikulum
                </span>
                <BookOpen size={20} color="#234B87" />
              </div>
              <div className="tabular-nums" style={{ fontSize: '28px', fontWeight: 700, marginTop: '8px' }}>
                {blok.data?.total_items ?? 0}
              </div>
              <Link to="/blok" style={{ fontSize: '13px', color: 'var(--color-primary)', textDecoration: 'none', fontWeight: 500 }}>
                Kelola Blok & Bobot →
              </Link>
            </div>

            <div className="card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)', fontWeight: 500 }}>
                  Total Dosen
                </span>
                <UserCheck size={20} color="#234B87" />
              </div>
              <div className="tabular-nums" style={{ fontSize: '28px', fontWeight: 700, marginTop: '8px' }}>
                {dosen.data?.total_items ?? 0}
              </div>
              <Link to="/dosen" style={{ fontSize: '13px', color: 'var(--color-primary)', textDecoration: 'none', fontWeight: 500 }}>
                Kelola Dosen →
              </Link>
            </div>

            <div className="card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)', fontWeight: 500 }}>
                  Tahun Akademik Aktif
                </span>
                <Calendar size={20} color="#D97706" />
              </div>
              <div className="tabular-nums" style={{ fontSize: '22px', fontWeight: 700, marginTop: '8px' }}>
                {activeTA ? activeTA.kode : '-'}
              </div>
              <div style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>
                {activeTA ? `Semester ${activeTA.semester}` : 'Belum ada periode aktif'}
              </div>
            </div>
          </div>

          <div
            className="card"
            style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: '12px' }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
              <Server size={20} color="#234B87" />
              <div>
                <div style={{ fontWeight: 600, fontSize: '15px' }}>Status Layanan Backend & PostgreSQL</div>
                <div style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>
                  Service: {health.data.service}
                </div>
              </div>
            </div>
            <span
              style={{
                padding: '4px 12px',
                borderRadius: '999px',
                fontSize: '12px',
                fontWeight: 600,
                backgroundColor: '#DCFCE7',
                color: '#166534',
              }}
            >
              {health.data.status.toUpperCase()}
            </span>
          </div>
        </div>
      )}
    </Layout>
  );
}
