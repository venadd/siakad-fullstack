import { useState, type FormEvent } from 'react';
import { AlertTriangle, CheckCircle2, Pencil, Plus, Search, Trash2, X } from 'lucide-react';
import { Layout } from '../../components/Layout';
import { ConfirmDialog, EmptyState, ErrorState, LoadingState } from '../../components/StateViews';
import {
  useBlokList,
  useCreateBlok,
  useDeleteBlok,
  useUpdateBlok,
} from '../../hooks/useLevel1';
import type {
  Blok,
  JenisKomponen,
  KomponenInput,
  UpsertBlokPayload,
} from '../../types/domain';

const JENIS_KOMPONEN_OPTIONS: JenisKomponen[] = ['MCQ', 'PBL', 'Skills_Lab', 'OSCE'];

function defaultKomponen(): KomponenInput[] {
  return [
    { nama_komponen: 'MCQ', bobot: 40, nilai_minimal_lulus: 60, is_wajib: true },
    { nama_komponen: 'PBL', bobot: 20, nilai_minimal_lulus: 60, is_wajib: true },
    { nama_komponen: 'Skills_Lab', bobot: 15, nilai_minimal_lulus: 60, is_wajib: true },
    { nama_komponen: 'OSCE', bobot: 25, nilai_minimal_lulus: 70, is_wajib: true },
  ];
}

export function BlokPage() {
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [semesterFilter, setSemesterFilter] = useState('');

  const [modalOpen, setModalOpen] = useState(false);
  const [editingBlok, setEditingBlok] = useState<Blok | null>(null);
  const [kode, setKode] = useState('');
  const [nama, setNama] = useState('');
  const [sks, setSks] = useState(6);
  const [semester, setSemester] = useState(1);
  const [prasyaratIDs, setPrasyaratIDs] = useState<string[]>([]);
  const [komponen, setKomponen] = useState<KomponenInput[]>(defaultKomponen);
  const [formError, setFormError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Blok | null>(null);

  const parsedSem = semesterFilter ? Number(semesterFilter) : undefined;
  const { data, isLoading, isError, error, refetch } = useBlokList({
    page,
    limit: 10,
    search: search.trim() || undefined,
    semester: parsedSem,
  });

  // Load up to 100 blocks for prerequisite options in modal
  const allBloksQuery = useBlokList({ page: 1, limit: 100 });

  const createMutation = useCreateBlok();
  const updateMutation = useUpdateBlok();
  const deleteMutation = useDeleteBlok();

  const totalBobot = komponen.reduce((acc, item) => acc + (Number.isFinite(item.bobot) ? item.bobot : 0), 0);
  const isBobotValid = Math.abs(totalBobot - 100) < 0.001;

  const openCreateModal = () => {
    setEditingBlok(null);
    setKode('');
    setNama('');
    setSks(6);
    setSemester(1);
    setPrasyaratIDs([]);
    setKomponen(defaultKomponen());
    setFormError(null);
    setModalOpen(true);
  };

  const openEditModal = (b: Blok) => {
    setEditingBlok(b);
    setKode(b.kode);
    setNama(b.nama);
    setSks(b.sks);
    setSemester(b.semester);
    setPrasyaratIDs(b.prasyarat_ids ?? []);
    setKomponen(
      b.komponen.map((k) => ({
        nama_komponen: k.nama_komponen,
        bobot: k.bobot,
        nilai_minimal_lulus: k.nilai_minimal_lulus,
        is_wajib: k.is_wajib,
      }))
    );
    setFormError(null);
    setModalOpen(true);
  };

  const addKomponenRow = () => {
    const used = new Set(komponen.map((k) => k.nama_komponen));
    const available = JENIS_KOMPONEN_OPTIONS.find((opt) => !used.has(opt));
    if (!available) return;
    setKomponen([
      ...komponen,
      {
        nama_komponen: available,
        bobot: 0,
        nilai_minimal_lulus: available === 'OSCE' ? 70 : 60,
        is_wajib: true,
      },
    ]);
  };

  const removeKomponenRow = (index: number) => {
    if (komponen.length <= 1) return;
    setKomponen(komponen.filter((_, idx) => idx !== index));
  };

  const updateKomponenRow = (index: number, patch: Partial<KomponenInput>) => {
    setKomponen(
      komponen.map((row, idx) => {
        if (idx !== index) return row;
        const next = { ...row, ...patch };
        if (patch.nama_komponen === 'OSCE' && next.nilai_minimal_lulus < 70) {
          next.nilai_minimal_lulus = 70;
        }
        return next;
      })
    );
  };

  const togglePrasyarat = (id: string) => {
    setPrasyaratIDs((prev) =>
      prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]
    );
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setFormError(null);

    if (!isBobotValid) {
      setFormError(`Total bobot komponen harus tepat 100.00% (saat ini ${totalBobot.toFixed(2)}%).`);
      return;
    }

    const osceInvalid = komponen.find(
      (k) => k.nama_komponen === 'OSCE' && k.nilai_minimal_lulus < 70
    );
    if (osceInvalid) {
      setFormError('Nilai minimal lulus komponen OSCE wajib minimal 70.00.');
      return;
    }

    const payload: UpsertBlokPayload = {
      kode: kode.trim(),
      nama: nama.trim(),
      sks,
      semester,
      prasyarat_ids: prasyaratIDs,
      komponen,
    };

    try {
      if (editingBlok) {
        await updateMutation.mutateAsync({ id: editingBlok.id, payload });
      } else {
        await createMutation.mutateAsync(payload);
      }
      setModalOpen(false);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Gagal menyimpan blok.');
    }
  };

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return;
    try {
      await deleteMutation.mutateAsync(deleteTarget.id);
      setDeleteTarget(null);
    } catch {
      setDeleteTarget(null);
    }
  };

  const isSubmitting = createMutation.isPending || updateMutation.isPending;

  return (
    <Layout
      title="Kurikulum & Master Blok"
      subtitle="Kelola blok kedokteran, prasyarat berjenjang, dan bobot komponen penilaian (total 100%)"
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
        <div
          className="card"
          style={{ display: 'flex', flexWrap: 'wrap', gap: '12px', alignItems: 'center', justifyContent: 'space-between' }}
        >
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: '10px', flex: 1, minWidth: '260px' }}>
            <div style={{ position: 'relative', flex: '1 1 220px', maxWidth: '300px' }}>
              <Search
                size={16}
                color="#64748B"
                style={{ position: 'absolute', left: '12px', top: '50%', transform: 'translateY(-50%)' }}
              />
              <input
                type="text"
                className="input"
                style={{ paddingLeft: '36px' }}
                placeholder="Cari kode atau nama blok..."
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
              />
            </div>

            <select
              className="select"
              style={{ width: '180px' }}
              value={semesterFilter}
              onChange={(e) => {
                setSemesterFilter(e.target.value);
                setPage(1);
              }}
            >
              <option value="">Semua Semester</option>
              {[1, 2, 3, 4, 5, 6, 7, 8].map((sem) => (
                <option key={sem} value={sem}>
                  Semester {sem}
                </option>
              ))}
            </select>
          </div>

          <button type="button" className="btn btn-primary" onClick={openCreateModal}>
            <Plus size={16} />
            Tambah Blok
          </button>
        </div>

        {isLoading && <LoadingState message="Memuat daftar blok kurikulum..." />}

        {isError && (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat daftar blok.'}
            onRetry={() => {
              void refetch();
            }}
          />
        )}

        {!isLoading && !isError && data && data.items.length === 0 && (
          <EmptyState
            title="Belum Ada Data Blok"
            description="Belum ada blok kurikulum yang terdaftar atau cocok dengan filter."
            actionLabel="Tambah Blok"
            onAction={openCreateModal}
          />
        )}

        {!isLoading && !isError && data && data.items.length > 0 && (
          <>
            <div className="table-wrapper">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Kode</th>
                    <th>Nama Blok</th>
                    <th>SKS / Sem</th>
                    <th>Prasyarat</th>
                    <th>Komponen Penilaian</th>
                    <th style={{ textAlign: 'right' }}>Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {data.items.map((b) => (
                    <tr key={b.id}>
                      <td className="tabular-nums" style={{ fontWeight: 700, whiteSpace: 'nowrap', color: 'var(--color-primary)' }}>
                        {b.kode}
                      </td>
                      <td style={{ fontWeight: 500 }}>{b.nama}</td>
                      <td className="tabular-nums" style={{ whiteSpace: 'nowrap' }}>
                        {b.sks} SKS · Sem {b.semester}
                      </td>
                      <td>
                        {b.prasyarat && b.prasyarat.length > 0 ? (
                          <div style={{ display: 'flex', flexWrap: 'wrap', gap: '4px' }}>
                            {b.prasyarat.map((p) => (
                              <span
                                key={p.id}
                                style={{
                                  padding: '2px 8px',
                                  borderRadius: '6px',
                                  fontSize: '12px',
                                  backgroundColor: '#F1F5F9',
                                  color: '#334155',
                                  fontWeight: 500,
                                }}
                              >
                                {p.kode}
                              </span>
                            ))}
                          </div>
                        ) : (
                          <span style={{ fontSize: '12px', color: 'var(--color-text-muted)' }}>Tidak ada</span>
                        )}
                      </td>
                      <td>
                        <div style={{ display: 'flex', flexWrap: 'wrap', gap: '6px' }}>
                          {b.komponen.map((k) => (
                            <span
                              key={k.id}
                              className="tabular-nums"
                              style={{
                                padding: '3px 8px',
                                borderRadius: '6px',
                                fontSize: '12px',
                                backgroundColor: k.nama_komponen === 'OSCE' ? '#FEF3C7' : 'var(--color-primary-light)',
                                color: k.nama_komponen === 'OSCE' ? '#92400E' : 'var(--color-primary)',
                                fontWeight: 600,
                              }}
                            >
                              {k.nama_komponen}: {k.bobot}% (min {k.nilai_minimal_lulus})
                            </span>
                          ))}
                        </div>
                      </td>
                      <td style={{ textAlign: 'right', whiteSpace: 'nowrap' }}>
                        <div style={{ display: 'inline-flex', gap: '8px' }}>
                          <button
                            type="button"
                            className="btn btn-secondary btn-sm"
                            onClick={() => openEditModal(b)}
                          >
                            <Pencil size={14} />
                            Ubah
                          </button>
                          <button
                            type="button"
                            className="btn btn-danger btn-sm"
                            onClick={() => setDeleteTarget(b)}
                          >
                            <Trash2 size={14} />
                            Hapus
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontSize: '13px', color: 'var(--color-text-secondary)' }}>
              <span>
                Menampilkan halaman {data.page} dari {Math.max(data.total_pages, 1)} ({data.total_items} blok)
              </span>
              <div style={{ display: 'flex', gap: '8px' }}>
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  disabled={page <= 1}
                  onClick={() => setPage((p) => Math.max(1, p - 1))}
                >
                  Sebelumnya
                </button>
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  disabled={page >= data.total_pages}
                  onClick={() => setPage((p) => p + 1)}
                >
                  Berikutnya
                </button>
              </div>
            </div>
          </>
        )}
      </div>

      {modalOpen && (
        <div className="modal-backdrop" role="dialog" aria-modal="true">
          <div className="modal-panel" style={{ maxWidth: '720px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '16px' }}>
              <h2 style={{ margin: 0, fontSize: '18px', fontWeight: 700 }}>
                {editingBlok ? 'Ubah Blok & Komponen' : 'Tambah Blok Baru'}
              </h2>
              <button
                type="button"
                aria-label="Tutup modal"
                className="btn btn-secondary btn-sm"
                onClick={() => setModalOpen(false)}
              >
                <X size={16} />
              </button>
            </div>

            {formError && (
              <div
                role="alert"
                style={{
                  padding: '10px 12px',
                  marginBottom: '14px',
                  borderRadius: '8px',
                  backgroundColor: '#FEF2F2',
                  border: '1px solid #FECACA',
                  color: '#991B1B',
                  fontSize: '13px',
                }}
              >
                {formError}
              </div>
            )}

            <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
              <div style={{ display: 'grid', gridTemplateColumns: '1fr 2fr', gap: '12px' }}>
                <div>
                  <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                    Kode Blok *
                  </label>
                  <input
                    type="text"
                    className="input"
                    placeholder="Contoh: BLK-1.1"
                    value={kode}
                    onChange={(e) => setKode(e.target.value)}
                    required
                  />
                </div>
                <div>
                  <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                    Nama Blok *
                  </label>
                  <input
                    type="text"
                    className="input"
                    value={nama}
                    onChange={(e) => setNama(e.target.value)}
                    required
                  />
                </div>
              </div>

              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '12px' }}>
                <div>
                  <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                    Jumlah SKS *
                  </label>
                  <input
                    type="number"
                    className="input"
                    min={1}
                    max={24}
                    value={sks}
                    onChange={(e) => setSks(Number(e.target.value))}
                    required
                  />
                </div>
                <div>
                  <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                    Semester Kurikulum *
                  </label>
                  <select
                    className="select"
                    value={semester}
                    onChange={(e) => setSemester(Number(e.target.value))}
                  >
                    {[1, 2, 3, 4, 5, 6, 7, 8].map((sem) => (
                      <option key={sem} value={sem}>
                        Semester {sem}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
                  <label style={{ fontSize: '13px', fontWeight: 600 }}>
                    Komponen Penilaian *
                  </label>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
                    <span
                      className="tabular-nums"
                      style={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: '6px',
                        padding: '4px 10px',
                        borderRadius: '999px',
                        fontSize: '12px',
                        fontWeight: 600,
                        backgroundColor: isBobotValid ? '#DCFCE7' : '#FEE2E2',
                        color: isBobotValid ? '#166534' : '#991B1B',
                      }}
                    >
                      {isBobotValid ? <CheckCircle2 size={14} /> : <AlertTriangle size={14} />}
                      Total Bobot: {totalBobot.toFixed(2)}% / 100%
                    </span>
                    {komponen.length < JENIS_KOMPONEN_OPTIONS.length && (
                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        onClick={addKomponenRow}
                      >
                        <Plus size={14} />
                        Tambah Komponen
                      </button>
                    )}
                  </div>
                </div>

                <div style={{ display: 'flex', flexDirection: 'column', gap: '8px' }}>
                  {komponen.map((row, idx) => (
                    <div
                      key={idx}
                      style={{
                        display: 'grid',
                        gridTemplateColumns: '1.3fr 1fr 1fr auto auto',
                        gap: '8px',
                        alignItems: 'center',
                        padding: '10px',
                        borderRadius: '8px',
                        backgroundColor: '#F8FAFC',
                        border: '1px solid var(--color-border)',
                      }}
                    >
                      <select
                        className="select"
                        value={row.nama_komponen}
                        onChange={(e) =>
                          updateKomponenRow(idx, {
                            nama_komponen: e.target.value as JenisKomponen,
                          })
                        }
                      >
                        {JENIS_KOMPONEN_OPTIONS.map((opt) => (
                          <option key={opt} value={opt}>
                            {opt}
                          </option>
                        ))}
                      </select>

                      <input
                        type="number"
                        className="input tabular-nums"
                        step="0.01"
                        min={0}
                        max={100}
                        placeholder="Bobot %"
                        value={row.bobot}
                        onChange={(e) =>
                          updateKomponenRow(idx, { bobot: Number(e.target.value) })
                        }
                      />

                      <input
                        type="number"
                        className="input tabular-nums"
                        step="0.01"
                        min={0}
                        max={100}
                        placeholder="Min Lulus"
                        value={row.nilai_minimal_lulus}
                        onChange={(e) =>
                          updateKomponenRow(idx, {
                            nilai_minimal_lulus: Number(e.target.value),
                          })
                        }
                      />

                      <label style={{ display: 'inline-flex', alignItems: 'center', gap: '4px', fontSize: '12px', whiteSpace: 'nowrap' }}>
                        <input
                          type="checkbox"
                          checked={row.is_wajib}
                          onChange={(e) =>
                            updateKomponenRow(idx, { is_wajib: e.target.checked })
                          }
                        />
                        Wajib
                      </label>

                      <button
                        type="button"
                        aria-label="Hapus komponen"
                        className="btn btn-danger btn-sm"
                        disabled={komponen.length <= 1}
                        onClick={() => removeKomponenRow(idx)}
                      >
                        <Trash2 size={14} />
                      </button>
                    </div>
                  ))}
                </div>
              </div>

              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '6px' }}>
                  Prasyarat Blok (Opsional)
                </label>
                <div
                  style={{
                    display: 'grid',
                    gridTemplateColumns: 'repeat(auto-fill, minmax(220px, 1fr))',
                    gap: '8px',
                    maxHeight: '140px',
                    overflowY: 'auto',
                    padding: '10px',
                    borderRadius: '8px',
                    border: '1px solid var(--color-border)',
                    backgroundColor: '#F8FAFC',
                  }}
                >
                  {(allBloksQuery.data?.items ?? [])
                    .filter((item) => item.id !== editingBlok?.id)
                    .map((candidate) => (
                      <label
                        key={candidate.id}
                        style={{ display: 'flex', alignItems: 'center', gap: '6px', fontSize: '13px', cursor: 'pointer' }}
                      >
                        <input
                          type="checkbox"
                          checked={prasyaratIDs.includes(candidate.id)}
                          onChange={() => togglePrasyarat(candidate.id)}
                        />
                        <span>
                          <strong>{candidate.kode}</strong> — {candidate.nama}
                        </span>
                      </label>
                    ))}
                </div>
              </div>

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px', marginTop: '6px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => setModalOpen(false)}
                  disabled={isSubmitting}
                >
                  Batal
                </button>
                <button
                  type="submit"
                  className="btn btn-primary"
                  disabled={isSubmitting || !isBobotValid}
                >
                  {isSubmitting ? 'Menyimpan...' : editingBlok ? 'Simpan Perubahan' : 'Simpan Blok'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title="Hapus Blok Kurikulum?"
        description={`Anda yakin ingin menghapus blok ${deleteTarget?.kode ?? ''} (${deleteTarget?.nama ?? ''})?`}
        isPending={deleteMutation.isPending}
        onConfirm={() => {
          void handleConfirmDelete();
        }}
        onCancel={() => setDeleteTarget(null)}
      />
    </Layout>
  );
}
