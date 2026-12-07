import { useState, type FormEvent } from 'react';
import { UserPlus } from 'lucide-react';
import { Layout } from '../../components/Layout';
import { SearchInput } from '../../components/SearchInput';
import { EmptyState, ErrorState, LoadingState } from '../../components/StateViews';
import { useAuth } from '../../context/AuthContext';
import {
  useBlokList,
  useDosenList,
  useTahunAkademikList,
} from '../../hooks/useLevel1';
import { useAssignBlokDosen, useBlokDosenList } from '../../hooks/useLevel2';

export function BlokDosenPage() {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin_akademik';

  const assignmentsQuery = useBlokDosenList({});
  const bloksQuery = useBlokList({ page: 1, limit: 100 });
  const dosensQuery = useDosenList({ page: 1, limit: 100 });
  const taQuery = useTahunAkademikList({ page: 1, limit: 20 });
  const assignMutation = useAssignBlokDosen();

  const [blokId, setBlokId] = useState('');
  const [dosenId, setDosenId] = useState('');
  const [taId, setTaId] = useState('');
  const [search, setSearch] = useState('');
  const [taFilter, setTaFilter] = useState('');
  const [feedback, setFeedback] = useState<string | null>(null);

  const selectedBlokId = blokId || bloksQuery.data?.items[0]?.id || '';
  const selectedDosenId = dosenId || dosensQuery.data?.items[0]?.id || '';
  const selectedTaId =
    taId ||
    taQuery.data?.items.find((t) => t.is_aktif)?.id ||
    taQuery.data?.items[0]?.id ||
    '';

  const handleAssign = async (e: FormEvent) => {
    e.preventDefault();
    setFeedback(null);
    if (!selectedBlokId || !selectedDosenId || !selectedTaId) return;
    try {
      await assignMutation.mutateAsync({
        blokId: selectedBlokId,
        payload: { dosen_id: selectedDosenId, tahun_akademik_id: selectedTaId },
      });
      setFeedback('Penugasan dosen ke blok berhasil disimpan.');
    } catch (err) {
      setFeedback(err instanceof Error ? err.message : 'Gagal menugaskan dosen.');
    }
  };

  return (
    <Layout
      title={isAdmin ? 'Penugasan Dosen Pengampu' : 'Blok yang Diampu'}
      subtitle={
        isAdmin
          ? 'Tentukan dosen yang berhak menilai pada blok dan tahun akademik tertentu'
          : 'Daftar blok kurikulum yang ditugaskan kepada Anda'
      }
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
        {isAdmin && (
          <form onSubmit={handleAssign} className="card" style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
            <h2 style={{ margin: 0, fontSize: '16px', fontWeight: 700 }}>Tambah Penugasan Blok Dosen</h2>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: '12px' }}>
              <div>
                <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Blok</label>
                <select className="select" value={selectedBlokId} onChange={(e) => setBlokId(e.target.value)}>
                  {(bloksQuery.data?.items ?? []).map((b) => (
                    <option key={b.id} value={b.id}>{b.kode} — {b.nama}</option>
                  ))}
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Dosen</label>
                <select className="select" value={selectedDosenId} onChange={(e) => setDosenId(e.target.value)}>
                  {(dosensQuery.data?.items ?? []).map((d) => (
                    <option key={d.id} value={d.id}>{d.nama} ({d.nip})</option>
                  ))}
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Tahun Akademik</label>
                <select className="select" value={selectedTaId} onChange={(e) => setTaId(e.target.value)}>
                  {(taQuery.data?.items ?? []).map((ta) => (
                    <option key={ta.id} value={ta.id}>{ta.kode} {ta.is_aktif ? '(Aktif)' : ''}</option>
                  ))}
                </select>
              </div>
            </div>
            {feedback && (
              <div style={{ fontSize: '13px', color: 'var(--color-primary)', fontWeight: 500 }}>{feedback}</div>
            )}
            <div>
              <button type="submit" className="btn btn-primary" disabled={assignMutation.isPending}>
                <UserPlus size={16} />
                {assignMutation.isPending ? 'Menyimpan...' : 'Tugaskan Dosen'}
              </button>
            </div>
          </form>
        )}

        {assignmentsQuery.isLoading && <LoadingState message="Memuat daftar penugasan blok..." />}
        {assignmentsQuery.isError && (
          <ErrorState
            message={
              assignmentsQuery.error instanceof Error
                ? assignmentsQuery.error.message
                : 'Gagal memuat daftar penugasan blok.'
            }
            onRetry={() => {
              void assignmentsQuery.refetch();
            }}
          />
        )}
        {!assignmentsQuery.isLoading && !assignmentsQuery.isError && assignmentsQuery.data?.length === 0 && (
          <EmptyState
            title="Belum Ada Penugasan Blok"
            description="Belum ada penugasan dosen pada blok kurikulum."
          />
        )}
        {!assignmentsQuery.isLoading && !assignmentsQuery.isError && (assignmentsQuery.data?.length ?? 0) > 0 && (() => {
          const allAssignments = assignmentsQuery.data ?? [];
          const q = search.trim().toLowerCase();
          const filtered = allAssignments.filter((a) => {
            if (taFilter && a.tahun_akademik_id !== taFilter) return false;
            if (!q) return true;
            return (
              a.dosen_nama.toLowerCase().includes(q) ||
              a.blok_kode.toLowerCase().includes(q) ||
              a.blok_nama.toLowerCase().includes(q) ||
              a.tahun_akademik_kode.toLowerCase().includes(q)
            );
          });

          return (
            <>
              <div
                className="card"
                style={{ display: 'flex', flexWrap: 'wrap', gap: '12px', alignItems: 'center', justifyContent: 'space-between' }}
              >
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: '10px', flex: '1 1 340px' }}>
                  <SearchInput
                    value={search}
                    onChange={setSearch}
                    placeholder="Cari nama dosen, kode blok, atau nama blok..."
                  />
                  <select
                    className="select"
                    style={{ width: '200px' }}
                    aria-label="Filter tahun akademik"
                    value={taFilter}
                    onChange={(e) => setTaFilter(e.target.value)}
                  >
                    <option value="">Semua Tahun Akademik</option>
                    {(taQuery.data?.items ?? []).map((ta) => (
                      <option key={ta.id} value={ta.id}>
                        {ta.kode} {ta.is_aktif ? '(Aktif)' : ''}
                      </option>
                    ))}
                  </select>
                </div>
                <span className="tabular-nums" style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>
                  Menampilkan {filtered.length} dari {allAssignments.length} penugasan
                </span>
              </div>

              {filtered.length === 0 ? (
                <EmptyState
                  title="Penugasan Tidak Ditemukan"
                  description="Tidak ada penugasan blok dosen yang cocok dengan kata kunci atau tahun akademik terpilih."
                />
              ) : (
                <div className="table-wrapper">
                  <table className="data-table">
                    <thead>
                      <tr>
                        <th>Tahun Akademik</th>
                        <th>Kode & Nama Blok</th>
                        <th>SKS / Sem</th>
                        <th>Dosen Pengampu</th>
                      </tr>
                    </thead>
                    <tbody>
                      {filtered.map((a) => (
                        <tr key={`${a.blok_id}-${a.dosen_id}-${a.tahun_akademik_id}`}>
                          <td className="tabular-nums" style={{ fontWeight: 600 }}>{a.tahun_akademik_kode}</td>
                          <td>
                            <strong style={{ color: 'var(--color-primary)' }}>{a.blok_kode}</strong> — {a.blok_nama}
                          </td>
                          <td className="tabular-nums">{a.sks} SKS · Sem {a.semester}</td>
                          <td>{a.dosen_nama}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </>
          );
        })()}
      </div>
    </Layout>
  );
}
