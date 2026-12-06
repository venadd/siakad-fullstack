import { BookOpen, Calendar, ClipboardList, Server, UserCheck, Users } from 'lucide-react';
import { Link } from 'react-router-dom';
import { Layout } from '../../components/Layout';
import { EmptyState, ErrorState, LoadingState, StatusBadge } from '../../components/StateViews';
import { useAuth } from '../../context/AuthContext';
import { useHealth } from '../../hooks/useHealth';
import {
  useBlokList,
  useDosenList,
  useMahasiswaList,
  useTahunAkademikList,
} from '../../hooks/useLevel1';
import { useBlokDosenList, useKrsOverview } from '../../hooks/useLevel2';

export function DashboardPage() {
  const { user } = useAuth();
  const health = useHealth();
  const tahunAkademik = useTahunAkademikList({ is_aktif: true, limit: 1 });

  const isAdmin = user?.role === 'admin_akademik';
  const isDosen = user?.role === 'dosen';
  const isMahasiswa = user?.role === 'mahasiswa';

  const mahasiswa = useMahasiswaList({ page: 1, limit: 1 });
  const dosen = useDosenList({ page: 1, limit: 1 });
  const blok = useBlokList({ page: 1, limit: 1 });
  const blokDosen = useBlokDosenList({});
  const krsOverview = useKrsOverview(
    { mahasiswa_id: user?.mahasiswa_id ?? undefined, semester_ambil: 1 },
    Boolean(isMahasiswa && user?.mahasiswa_id)
  );

  const activeTA = tahunAkademik.data?.items[0];

  const isLoading =
    health.isLoading ||
    tahunAkademik.isLoading ||
    (isAdmin && (mahasiswa.isLoading || dosen.isLoading || blok.isLoading)) ||
    (isDosen && blokDosen.isLoading) ||
    (isMahasiswa && krsOverview.isLoading);

  const isError =
    health.isError ||
    tahunAkademik.isError ||
    (isAdmin && (mahasiswa.isError || dosen.isError || blok.isError)) ||
    (isDosen && blokDosen.isError) ||
    (isMahasiswa && krsOverview.isError);

  return (
    <Layout
      title="Dashboard Akademik"
      subtitle={`Selamat datang, ${user?.nama ?? 'Pengguna'}`}
    >
      {isLoading && <LoadingState message="Memuat ringkasan dashboard..." rows={3} />}

      {isError && (
        <ErrorState
          message="Gagal memuat data ringkasan dari backend API."
          onRetry={() => {
            void health.refetch();
            void tahunAkademik.refetch();
          }}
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
          {isAdmin && (
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: '16px' }}>
              <div className="card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)', fontWeight: 500 }}>Total Mahasiswa</span>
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
                  <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)', fontWeight: 500 }}>Total Blok Kurikulum</span>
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
                  <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)', fontWeight: 500 }}>Total Dosen</span>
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
                  <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)', fontWeight: 500 }}>Tahun Akademik Aktif</span>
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
          )}

          {isDosen && (
            <div className="card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
                <h2 style={{ margin: 0, fontSize: '16px', fontWeight: 700 }}>Blok yang Anda Ampu</h2>
                <Link to="/blok-dosen" className="btn btn-secondary btn-sm">Lihat Semua</Link>
              </div>
              {blokDosen.data && blokDosen.data.length > 0 ? (
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: '10px' }}>
                  {blokDosen.data.map((item) => (
                    <div
                      key={`${item.blok_id}-${item.tahun_akademik_id}`}
                      style={{
                        padding: '12px 16px',
                        borderRadius: '10px',
                        border: '1px solid var(--color-border)',
                        backgroundColor: '#F8FAFC',
                      }}
                    >
                      <div style={{ fontWeight: 700, color: 'var(--color-primary)' }}>{item.blok_kode}</div>
                      <div style={{ fontSize: '13px' }}>{item.blok_nama}</div>
                      <div style={{ fontSize: '12px', color: 'var(--color-text-secondary)', marginTop: '4px' }}>
                        TA: {item.tahun_akademik_kode} · {item.sks} SKS
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <p style={{ margin: 0, fontSize: '14px', color: 'var(--color-text-secondary)' }}>
                  Belum ada penugasan blok pada tahun akademik aktif.
                </p>
              )}
            </div>
          )}

          {isMahasiswa && krsOverview.data && (
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: '16px' }}>
              <div className="card">
                <div style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>Identitas Mahasiswa</div>
                <div style={{ fontSize: '18px', fontWeight: 700, marginTop: '6px' }}>{krsOverview.data.mahasiswa.nama}</div>
                <div className="tabular-nums" style={{ fontSize: '13px', color: 'var(--color-text-secondary)', marginTop: '2px' }}>
                  {krsOverview.data.mahasiswa.nim} · Angkatan {krsOverview.data.mahasiswa.angkatan}
                </div>
                <div style={{ marginTop: '10px' }}>
                  <StatusBadge status={krsOverview.data.mahasiswa.status} />
                </div>
              </div>

              <div className="card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>SKS Diambil (Sem 1)</span>
                  <ClipboardList size={20} color="#234B87" />
                </div>
                <div className="tabular-nums" style={{ fontSize: '28px', fontWeight: 700, marginTop: '8px' }}>
                  {krsOverview.data.total_sks_diambil} / {krsOverview.data.max_sks}
                </div>
                <Link to="/krs" style={{ fontSize: '13px', color: 'var(--color-primary)', textDecoration: 'none', fontWeight: 500 }}>
                  Buka Halaman KRS Blok →
                </Link>
              </div>
            </div>
          )}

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
