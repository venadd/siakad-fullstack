import { useState } from 'react';
import { Award, Download, FileText } from 'lucide-react';
import { transkripApi } from '../../api/level3';
import { Layout } from '../../components/Layout';
import { EmptyState, ErrorState, LoadingState, StatusBadge } from '../../components/StateViews';
import { useAuth } from '../../context/AuthContext';
import { useMahasiswaList } from '../../hooks/useLevel1';
import { useTranskrip } from '../../hooks/useLevel3';
import type { StatusKelulusan } from '../../types/domain';

const STATUS_STYLE: Record<StatusKelulusan, { bg: string; fg: string; label: string }> = {
  BELUM_DINILAI: { bg: '#F1F5F9', fg: '#475569', label: 'Belum Dinilai' },
  LULUS: { bg: '#DCFCE7', fg: '#166534', label: 'Lulus' },
  TIDAK_LULUS: { bg: '#FEE2E2', fg: '#991B1B', label: 'Tidak Lulus' },
};

export function TranskripPage() {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin_akademik';

  const [selectedMhsId, setSelectedMhsId] = useState('');
  const [exportErr, setExportErr] = useState<string | null>(null);
  const [exporting, setExporting] = useState<'csv' | 'pdf' | null>(null);

  const mhsListQuery = useMahasiswaList({ page: 1, limit: 50 });
  const targetMhsId = isAdmin
    ? selectedMhsId || mhsListQuery.data?.items[0]?.id
    : user?.mahasiswa_id ?? undefined;

  const transkripQuery = useTranskrip(targetMhsId);
  const data = transkripQuery.data;

  const handleExport = async (format: 'csv' | 'pdf') => {
    if (!targetMhsId) return;
    setExportErr(null);
    setExporting(format);
    try {
      await transkripApi.downloadExport(targetMhsId, format);
    } catch (err) {
      setExportErr(err instanceof Error ? err.message : `Gagal mengekspor ${format.toUpperCase()}.`);
    } finally {
      setExporting(null);
    }
  };

  return (
    <Layout
      title="Transkrip Akademik & IPK"
      subtitle="Rekapitulasi nilai blok per semester, IPS, IPK kumulatif, serta ekspor CSV/PDF"
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
        <div
          className="card"
          style={{ display: 'flex', flexWrap: 'wrap', gap: '12px', alignItems: 'center', justifyContent: 'space-between' }}
        >
          {isAdmin ? (
            <div style={{ minWidth: '260px' }}>
              <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>
                Pilih Mahasiswa
              </label>
              <select
                className="select"
                value={targetMhsId ?? ''}
                onChange={(e) => setSelectedMhsId(e.target.value)}
              >
                {(mhsListQuery.data?.items ?? []).map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.nim} — {m.nama}
                  </option>
                ))}
              </select>
            </div>
          ) : (
            <div style={{ fontSize: '14px', fontWeight: 600 }}>
              Transkrip Resmi Mahasiswa
            </div>
          )}

          <div style={{ display: 'flex', gap: '10px' }}>
            <button
              type="button"
              className="btn btn-secondary"
              disabled={!targetMhsId || exporting !== null}
              onClick={() => {
                void handleExport('csv');
              }}
            >
              <Download size={16} />
              {exporting === 'csv' ? 'Mengunduh...' : 'Ekspor CSV'}
            </button>
            <button
              type="button"
              className="btn btn-primary"
              disabled={!targetMhsId || exporting !== null}
              onClick={() => {
                void handleExport('pdf');
              }}
            >
              <FileText size={16} />
              {exporting === 'pdf' ? 'Mengunduh...' : 'Ekspor PDF'}
            </button>
          </div>
        </div>

        {exportErr && (
          <div role="alert" style={{ padding: '10px 14px', borderRadius: '8px', backgroundColor: '#FEF2F2', color: '#991B1B', fontSize: '13px' }}>
            {exportErr}
          </div>
        )}

        {transkripQuery.isLoading && <LoadingState message="Memuat transkrip akademik..." />}

        {transkripQuery.isError && (
          <ErrorState
            message={
              transkripQuery.error instanceof Error
                ? transkripQuery.error.message
                : 'Gagal memuat transkrip akademik.'
            }
            onRetry={() => {
              void transkripQuery.refetch();
            }}
          />
        )}

        {!transkripQuery.isLoading && !transkripQuery.isError && !data && (
          <EmptyState
            title="Data Transkrip Belum Tersedia"
            description="Pilih mahasiswa atau pastikan akun mahasiswa telah tertaut dengan profil akademik."
          />
        )}

        {!transkripQuery.isLoading && !transkripQuery.isError && data && (
          <>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: '16px' }}>
              <div className="card">
                <div style={{ fontSize: '12px', color: 'var(--color-text-secondary)' }}>Profil Mahasiswa</div>
                <div style={{ fontSize: '17px', fontWeight: 700, marginTop: '4px' }}>{data.mahasiswa.nama}</div>
                <div className="tabular-nums" style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>
                  {data.mahasiswa.nim} · Angkatan {data.mahasiswa.angkatan}
                </div>
                <div style={{ marginTop: '8px' }}>
                  <StatusBadge status={data.mahasiswa.status} />
                </div>
              </div>

              <div className="card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>IPK Kumulatif</span>
                  <Award size={20} color="#D97706" />
                </div>
                <div className="tabular-nums" style={{ fontSize: '30px', fontWeight: 700, color: 'var(--color-primary)', marginTop: '6px' }}>
                  {data.ipk.toFixed(2)}
                </div>
                <div style={{ fontSize: '12px', color: 'var(--color-text-secondary)' }}>Skala 4.00 (attempt terbaru per blok)</div>
              </div>

              <div className="card">
                <div style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>Total SKS Lulus</div>
                <div className="tabular-nums" style={{ fontSize: '30px', fontWeight: 700, marginTop: '6px' }}>
                  {data.total_sks_lulus} SKS
                </div>
                <div style={{ fontSize: '12px', color: 'var(--color-text-secondary)' }}>
                  Total SKS dinilai (unik): {data.total_sks_kumulatif} SKS
                </div>
              </div>
            </div>

            {data.semester_list.length === 0 ? (
              <EmptyState
                title="Belum Ada Riwayat KRS & Nilai"
                description="Mahasiswa belum memiliki blok yang terdaftar atau dinilai pada transkrip."
              />
            ) : (
              data.semester_list.map((sem) => (
                <div key={`${sem.tahun_akademik_id}-${sem.semester_ambil}`} className="card" style={{ padding: 0, overflow: 'hidden' }}>
                  <div
                    style={{
                      padding: '14px 20px',
                      backgroundColor: 'var(--color-primary-light)',
                      borderBottom: '1px solid var(--color-border)',
                      display: 'flex',
                      justifyContent: 'space-between',
                      alignItems: 'center',
                      flexWrap: 'wrap',
                      gap: '8px',
                    }}
                  >
                    <div style={{ fontWeight: 700, color: 'var(--color-primary)' }}>
                      Semester {sem.semester_ambil} — {sem.tahun_akademik_kode}
                    </div>
                    <div className="tabular-nums" style={{ fontSize: '14px', fontWeight: 700, color: 'var(--color-primary)' }}>
                      IPS: {sem.ips.toFixed(2)} · {sem.total_sks} SKS
                    </div>
                  </div>

                  <div style={{ overflowX: 'auto' }}>
                    <table className="data-table">
                      <thead>
                        <tr>
                          <th>Blok</th>
                          <th>SKS</th>
                          <th>Attempt</th>
                          <th>Rincian Komponen</th>
                          <th>Nilai Akhir</th>
                          <th>Status</th>
                        </tr>
                      </thead>
                      <tbody>
                        {sem.blok_list.map((b) => {
                          const badge = STATUS_STYLE[b.status];
                          return (
                            <tr key={b.krs_blok_id}>
                              <td>
                                <strong style={{ color: 'var(--color-primary)' }}>{b.kode}</strong> — {b.nama}
                              </td>
                              <td className="tabular-nums">{b.sks}</td>
                              <td className="tabular-nums">Ke-{b.attempt_ke}</td>
                              <td>
                                <div style={{ display: 'flex', flexWrap: 'wrap', gap: '6px' }}>
                                  {b.komponen.map((k) => (
                                    <span
                                      key={k.blok_komponen_id}
                                      className="tabular-nums"
                                      style={{
                                        padding: '2px 8px',
                                        borderRadius: '6px',
                                        fontSize: '12px',
                                        backgroundColor: '#F8FAFC',
                                        border: '1px solid var(--color-border)',
                                      }}
                                    >
                                      {k.nama_komponen}:{' '}
                                      <strong>
                                        {k.nilai_efektif !== undefined && k.nilai_efektif !== null
                                          ? k.nilai_efektif.toFixed(1)
                                          : '-'}
                                      </strong>
                                      {k.nilai_remedial !== undefined && k.nilai_remedial !== null ? ' (Rem)' : ''}
                                    </span>
                                  ))}
                                </div>
                              </td>
                              <td className="tabular-nums" style={{ fontWeight: 700, whiteSpace: 'nowrap' }}>
                                {b.nilai_akhir !== undefined && b.nilai_akhir !== null
                                  ? `${b.nilai_akhir.toFixed(2)} (${b.nilai_huruf ?? '-'})`
                                  : '-'}
                              </td>
                              <td>
                                <span
                                  style={{
                                    padding: '3px 10px',
                                    borderRadius: '999px',
                                    fontSize: '12px',
                                    fontWeight: 600,
                                    backgroundColor: badge.bg,
                                    color: badge.fg,
                                    whiteSpace: 'nowrap',
                                  }}
                                >
                                  {badge.label}
                                </span>
                              </td>
                            </tr>
                          );
                        })}
                      </tbody>
                    </table>
                  </div>
                </div>
              ))
            )}
          </>
        )}
      </div>
    </Layout>
  );
}
