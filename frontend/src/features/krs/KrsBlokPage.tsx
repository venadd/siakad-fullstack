import { useState } from 'react';
import { AlertCircle, CheckCircle2, Lock, PlusCircle, RotateCcw } from 'lucide-react';
import { Layout } from '../../components/Layout';
import { MahasiswaSelector } from '../../components/MahasiswaSelector';
import { SearchInput } from '../../components/SearchInput';
import { EmptyState, ErrorState, LoadingState, StatusBadge } from '../../components/StateViews';
import { useAuth } from '../../context/AuthContext';
import { useMahasiswaList } from '../../hooks/useLevel1';
import { useKrsOverview, useRegisterKrs } from '../../hooks/useLevel2';
import type { StatusKelulusan } from '../../types/domain';

const KELULUSAN_STYLE: Record<StatusKelulusan, { bg: string; fg: string; label: string }> = {
  BELUM_DINILAI: { bg: '#F1F5F9', fg: '#475569', label: 'Belum Dinilai' },
  LULUS: { bg: '#DCFCE7', fg: '#166534', label: 'Lulus' },
  TIDAK_LULUS: { bg: '#FEE2E2', fg: '#991B1B', label: 'Tidak Lulus' },
};

export function KrsBlokPage() {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin_akademik';

  const [mhsSearch, setMhsSearch] = useState<string>('');
  const [selectedMhsId, setSelectedMhsId] = useState<string>('');
  const [blokSearch, setBlokSearch] = useState<string>('');
  const [semesterAmbil, setSemesterAmbil] = useState<number>(1);
  const [actionMsg, setActionMsg] = useState<{ type: 'ok' | 'err'; text: string } | null>(null);

  const mhsListQuery = useMahasiswaList({
    page: 1,
    limit: 25,
    search: mhsSearch.trim() || undefined,
  });
  const mhsItems = mhsListQuery.data?.items ?? [];
  const targetMhsId = isAdmin
    ? (mhsItems.some((m) => m.id === selectedMhsId) ? selectedMhsId : mhsItems[0]?.id)
    : (user?.mahasiswa_id ?? undefined);

  const overviewQuery = useKrsOverview(
    {
      mahasiswa_id: targetMhsId,
      semester_ambil: semesterAmbil,
    },
    Boolean(targetMhsId)
  );

  const registerMutation = useRegisterKrs();

  const handleRegister = async (blokId: string) => {
    if (!overviewQuery.data) return;
    setActionMsg(null);
    try {
      await registerMutation.mutateAsync({
        mahasiswa_id: overviewQuery.data.mahasiswa.id,
        blok_id: blokId,
        tahun_akademik_id: overviewQuery.data.tahun_akademik.id,
        semester_ambil: semesterAmbil,
      });
      setActionMsg({ type: 'ok', text: 'Registrasi blok ke KRS berhasil disimpan.' });
    } catch (err) {
      setActionMsg({
        type: 'err',
        text: err instanceof Error ? err.message : 'Gagal mendaftarkan blok ke KRS.',
      });
    }
  };

  const overview = overviewQuery.data;
  const sksPercentage = overview
    ? Math.min(100, Math.round((overview.total_sks_diambil / overview.max_sks) * 100))
    : 0;

  return (
    <Layout
      title="Kartu Rencana Studi (KRS Blok)"
      subtitle="Registrasi blok kedokteran dengan validasi prasyarat, status aktif, dan batas maksimal 24 SKS"
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
        <div
          className="card"
          style={{ display: 'flex', flexWrap: 'wrap', gap: '16px', alignItems: 'center', justifyContent: 'space-between' }}
        >
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: '12px', alignItems: 'flex-end', flex: '1 1 420px' }}>
            {isAdmin && (
              <MahasiswaSelector
                search={mhsSearch}
                onSearchChange={setMhsSearch}
                items={mhsItems}
                selectedId={targetMhsId}
                onSelect={setSelectedMhsId}
                isLoading={mhsListQuery.isLoading}
                showStatus
              />
            )}

            <div>
              <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>
                Semester Ambil
              </label>
              <select
                className="select"
                style={{ width: '160px' }}
                value={semesterAmbil}
                onChange={(e) => setSemesterAmbil(Number(e.target.value))}
              >
                {[1, 2, 3, 4, 5, 6, 7, 8].map((sem) => (
                  <option key={sem} value={sem}>
                    Semester {sem}
                  </option>
                ))}
              </select>
            </div>
          </div>

          {overview && (
            <div style={{ minWidth: '260px', flex: '0 1 340px' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '13px', fontWeight: 600, marginBottom: '6px' }}>
                <span>Beban SKS Diambil</span>
                <span className="tabular-nums" style={{ color: 'var(--color-primary)' }}>
                  {overview.total_sks_diambil} / {overview.max_sks} SKS (Sisa {overview.sisa_sks})
                </span>
              </div>
              <div
                style={{
                  height: '10px',
                  backgroundColor: '#E2E8F0',
                  borderRadius: '999px',
                  overflow: 'hidden',
                }}
              >
                <div
                  style={{
                    width: `${sksPercentage}%`,
                    height: '100%',
                    backgroundColor: overview.total_sks_diambil >= 24 ? '#D97706' : '#234B87',
                    transition: 'width 0.2s ease',
                  }}
                />
              </div>
            </div>
          )}
        </div>

        {actionMsg && (
          <div
            role="alert"
            style={{
              padding: '12px 16px',
              borderRadius: '8px',
              backgroundColor: actionMsg.type === 'ok' ? '#DCFCE7' : '#FEF2F2',
              border: `1px solid ${actionMsg.type === 'ok' ? '#86EFAC' : '#FECACA'}`,
              color: actionMsg.type === 'ok' ? '#166534' : '#991B1B',
              fontSize: '14px',
            }}
          >
            {actionMsg.text}
          </div>
        )}

        {overviewQuery.isLoading && <LoadingState message="Memuat data KRS Blok..." />}

        {overviewQuery.isError && (
          <ErrorState
            message={
              overviewQuery.error instanceof Error
                ? overviewQuery.error.message
                : 'Gagal memuat data KRS Blok.'
            }
            onRetry={() => {
              void overviewQuery.refetch();
            }}
          />
        )}

        {!overviewQuery.isLoading && !overviewQuery.isError && !overview && (
          <EmptyState
            title="Profil Mahasiswa Belum Tersedia"
            description="Akun ini belum tertaut dengan data mahasiswa."
          />
        )}

        {overview && (
          <>
            <div className="card" style={{ display: 'flex', flexWrap: 'wrap', justifyContent: 'space-between', gap: '12px', alignItems: 'center' }}>
              <div>
                <div style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>Mahasiswa</div>
                <div style={{ fontSize: '16px', fontWeight: 700 }}>
                  {overview.mahasiswa.nama}{' '}
                  <span className="tabular-nums" style={{ fontWeight: 500, color: 'var(--color-text-secondary)' }}>
                    ({overview.mahasiswa.nim})
                  </span>
                </div>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
                <span style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>
                  Periode: <strong>{overview.tahun_akademik.kode}</strong>
                </span>
                <StatusBadge status={overview.mahasiswa.status} />
              </div>
            </div>

            <div>
              <div
                style={{
                  display: 'flex',
                  flexWrap: 'wrap',
                  justifyContent: 'space-between',
                  alignItems: 'center',
                  gap: '12px',
                  marginBottom: '12px',
                }}
              >
                <h2 style={{ margin: 0, fontSize: '17px', fontWeight: 700 }}>
                  Daftar Blok Tersedia
                </h2>
                {overview.blok_tersedia.length > 0 && (
                  <SearchInput
                    value={blokSearch}
                    onChange={setBlokSearch}
                    placeholder="Cari kode atau nama blok..."
                    minWidth="220px"
                    maxWidth="280px"
                  />
                )}
              </div>
              {(() => {
                const q = blokSearch.trim().toLowerCase();
                const filteredBlok = q
                  ? overview.blok_tersedia.filter(
                      (b) =>
                        b.kode.toLowerCase().includes(q) ||
                        b.nama.toLowerCase().includes(q)
                    )
                  : overview.blok_tersedia;

                if (overview.blok_tersedia.length === 0) {
                  return (
                    <EmptyState
                      title="Belum Ada Blok Kurikulum"
                      description="Admin akademik belum menambahkan master blok kurikulum."
                    />
                  );
                }
                if (filteredBlok.length === 0) {
                  return (
                    <EmptyState
                      title="Blok Tidak Ditemukan"
                      description="Tidak ada blok yang cocok dengan kata kunci pencarian Anda."
                    />
                  );
                }
                return (
                <div className="table-wrapper">
                  <table className="data-table">
                    <thead>
                      <tr>
                        <th>Kode & Nama Blok</th>
                        <th>SKS / Sem</th>
                        <th>Prasyarat</th>
                        <th>Kelayakan Registrasi</th>
                        <th style={{ textAlign: 'right' }}>Aksi</th>
                      </tr>
                    </thead>
                    <tbody>
                      {filteredBlok.map((b) => (
                        <tr key={b.id}>
                          <td>
                            <div style={{ fontWeight: 700, color: 'var(--color-primary)' }}>{b.kode}</div>
                            <div style={{ fontSize: '13px' }}>{b.nama}</div>
                          </td>
                          <td className="tabular-nums" style={{ whiteSpace: 'nowrap' }}>
                            {b.sks} SKS · Sem {b.semester}
                          </td>
                          <td>
                            {b.prasyarat_terpenuhi ? (
                              <span
                                style={{
                                  display: 'inline-flex',
                                  alignItems: 'center',
                                  gap: '4px',
                                  fontSize: '12px',
                                  fontWeight: 600,
                                  color: '#166534',
                                }}
                              >
                                <CheckCircle2 size={14} /> Terpenuhi
                              </span>
                            ) : (
                              <span
                                style={{
                                  display: 'inline-flex',
                                  alignItems: 'center',
                                  gap: '4px',
                                  fontSize: '12px',
                                  fontWeight: 600,
                                  color: '#991B1B',
                                }}
                              >
                                <AlertCircle size={14} /> Kurang: {b.prasyarat_kurang.join(', ')}
                              </span>
                            )}
                          </td>
                          <td>
                            {b.bisa_registrasi ? (
                              <span
                                style={{
                                  display: 'inline-flex',
                                  alignItems: 'center',
                                  gap: '4px',
                                  padding: '3px 10px',
                                  borderRadius: '999px',
                                  fontSize: '12px',
                                  fontWeight: 600,
                                  backgroundColor: b.bisa_ambil_ulang ? '#FEF3C7' : '#DCFCE7',
                                  color: b.bisa_ambil_ulang ? '#92400E' : '#166534',
                                }}
                              >
                                {b.bisa_ambil_ulang
                                  ? `Bisa Ambil Ulang (Attempt #${b.attempt_berikutnya})`
                                  : 'Dapat Diambil'}
                              </span>
                            ) : (
                              <span
                                style={{
                                  display: 'inline-flex',
                                  alignItems: 'center',
                                  gap: '4px',
                                  fontSize: '12px',
                                  color: '#991B1B',
                                  fontWeight: 500,
                                }}
                              >
                                <Lock size={13} /> {b.alasan_blokir}
                              </span>
                            )}
                          </td>
                          <td style={{ textAlign: 'right', whiteSpace: 'nowrap' }}>
                            <button
                              type="button"
                              className="btn btn-primary btn-sm"
                              disabled={!b.bisa_registrasi || registerMutation.isPending}
                              onClick={() => {
                                void handleRegister(b.id);
                              }}
                            >
                              {b.bisa_ambil_ulang ? <RotateCcw size={14} /> : <PlusCircle size={14} />}
                              {b.bisa_ambil_ulang ? 'Ambil Ulang' : 'Daftar Blok'}
                            </button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                );
              })()}
            </div>

            <div>
              <h2 style={{ margin: '0 0 12px', fontSize: '17px', fontWeight: 700 }}>
                KRS Terdaftar (Semester {semesterAmbil} — {overview.tahun_akademik.kode})
              </h2>
              {overview.daftar_krs.length === 0 ? (
                <EmptyState
                  title="Belum Ada Blok Terdaftar"
                  description="Pilih blok yang memenuhi prasyarat di atas untuk mendaftar KRS pada semester ini."
                />
              ) : (
                <div className="table-wrapper">
                  <table className="data-table">
                    <thead>
                      <tr>
                        <th>Blok</th>
                        <th>SKS</th>
                        <th>Attempt</th>
                        <th>Nilai Akhir</th>
                        <th>Status Kelulusan</th>
                      </tr>
                    </thead>
                    <tbody>
                      {overview.daftar_krs.map((item) => {
                        const badge = KELULUSAN_STYLE[item.status];
                        return (
                          <tr key={item.id}>
                            <td>
                              <strong style={{ color: 'var(--color-primary)' }}>{item.blok_kode}</strong> — {item.blok_nama}
                            </td>
                            <td className="tabular-nums">{item.sks} SKS</td>
                            <td className="tabular-nums">Ke-{item.attempt_ke}</td>
                            <td className="tabular-nums">
                              {item.nilai_akhir !== undefined && item.nilai_akhir !== null
                                ? `${item.nilai_akhir.toFixed(2)} (${item.nilai_huruf ?? '-'})`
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
              )}
            </div>
          </>
        )}
      </div>
    </Layout>
  );
}
