import { useState, type FormEvent } from 'react';
import { Pencil, Plus, Search, Trash2, X } from 'lucide-react';
import { Layout } from '../../components/Layout';
import {
  ConfirmDialog,
  EmptyState,
  ErrorState,
  LoadingState,
  StatusBadge,
} from '../../components/StateViews';
import {
  useCreateMahasiswa,
  useDeleteMahasiswa,
  useMahasiswaList,
  useUpdateMahasiswa,
} from '../../hooks/useLevel1';
import type {
  Mahasiswa,
  StatusMahasiswa,
  UpsertMahasiswaPayload,
} from '../../types/domain';

const NIM_PATTERN = /^[A-Z][0-9]{2}\.[0-9]{4}\.[0-9]{5}$/;

const EMPTY_FORM: UpsertMahasiswaPayload = {
  nim: '',
  nama: '',
  email: '',
  angkatan: 2024,
  status: 'aktif',
};

export function MahasiswaPage() {
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [angkatanFilter, setAngkatanFilter] = useState('');

  const [modalOpen, setModalOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<Mahasiswa | null>(null);
  const [form, setForm] = useState<UpsertMahasiswaPayload>(EMPTY_FORM);
  const [formError, setFormError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Mahasiswa | null>(null);

  const parsedAngkatan = angkatanFilter.trim() !== '' ? Number(angkatanFilter) : undefined;

  const { data, isLoading, isError, error, refetch } = useMahasiswaList({
    page,
    limit: 10,
    search: search.trim() || undefined,
    status: statusFilter || undefined,
    angkatan: Number.isFinite(parsedAngkatan) ? parsedAngkatan : undefined,
  });

  const createMutation = useCreateMahasiswa();
  const updateMutation = useUpdateMahasiswa();
  const deleteMutation = useDeleteMahasiswa();

  const openCreateModal = () => {
    setEditingItem(null);
    setForm(EMPTY_FORM);
    setFormError(null);
    setModalOpen(true);
  };

  const openEditModal = (m: Mahasiswa) => {
    setEditingItem(m);
    setForm({
      nim: m.nim,
      nama: m.nama,
      email: m.email,
      angkatan: m.angkatan,
      status: m.status,
    });
    setFormError(null);
    setModalOpen(true);
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setFormError(null);

    if (!NIM_PATTERN.test(form.nim.trim())) {
      setFormError('Format NIM wajib sesuai pola, misalnya A12.2024.00001.');
      return;
    }
    if (!form.nama.trim()) {
      setFormError('Nama mahasiswa wajib diisi.');
      return;
    }

    try {
      if (editingItem) {
        await updateMutation.mutateAsync({ id: editingItem.id, payload: form });
      } else {
        await createMutation.mutateAsync(form);
      }
      setModalOpen(false);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Gagal menyimpan data mahasiswa.');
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
      title="Master Data Mahasiswa"
      subtitle="Kelola profil mahasiswa Program Studi Kedokteran beserta status akademik"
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
                placeholder="Cari NIM, nama, atau email..."
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
              />
            </div>

            <select
              className="select"
              style={{ width: '160px' }}
              value={statusFilter}
              onChange={(e) => {
                setStatusFilter(e.target.value);
                setPage(1);
              }}
            >
              <option value="">Semua Status</option>
              <option value="aktif">Aktif</option>
              <option value="cuti">Cuti</option>
              <option value="lulus">Lulus</option>
              <option value="dropout">Dropout</option>
            </select>

            <input
              type="number"
              className="input"
              style={{ width: '140px' }}
              placeholder="Angkatan"
              value={angkatanFilter}
              onChange={(e) => {
                setAngkatanFilter(e.target.value);
                setPage(1);
              }}
            />
          </div>

          <button type="button" className="btn btn-primary" onClick={openCreateModal}>
            <Plus size={16} />
            Tambah Mahasiswa
          </button>
        </div>

        {isLoading && <LoadingState message="Memuat daftar mahasiswa..." />}

        {isError && (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat data mahasiswa.'}
            onRetry={() => {
              void refetch();
            }}
          />
        )}

        {!isLoading && !isError && data && data.items.length === 0 && (
          <EmptyState
            title="Data Mahasiswa Tidak Ditemukan"
            description="Belum ada data mahasiswa atau tidak ada hasil yang cocok dengan pencarian/filter saat ini."
            actionLabel="Tambah Mahasiswa"
            onAction={openCreateModal}
          />
        )}

        {!isLoading && !isError && data && data.items.length > 0 && (
          <>
            <div className="table-wrapper">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>NIM</th>
                    <th>Nama Lengkap</th>
                    <th>Email</th>
                    <th>Angkatan</th>
                    <th>Status</th>
                    <th style={{ textAlign: 'right' }}>Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {data.items.map((m) => (
                    <tr key={m.id}>
                      <td className="tabular-nums" style={{ fontWeight: 600, whiteSpace: 'nowrap' }}>
                        {m.nim}
                      </td>
                      <td>{m.nama}</td>
                      <td style={{ color: 'var(--color-text-secondary)' }}>{m.email}</td>
                      <td className="tabular-nums">{m.angkatan}</td>
                      <td>
                        <StatusBadge status={m.status} />
                      </td>
                      <td style={{ textAlign: 'right', whiteSpace: 'nowrap' }}>
                        <div style={{ display: 'inline-flex', gap: '8px' }}>
                          <button
                            type="button"
                            className="btn btn-secondary btn-sm"
                            onClick={() => openEditModal(m)}
                          >
                            <Pencil size={14} />
                            Ubah
                          </button>
                          <button
                            type="button"
                            className="btn btn-danger btn-sm"
                            onClick={() => setDeleteTarget(m)}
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
                Menampilkan halaman {data.page} dari {Math.max(data.total_pages, 1)} ({data.total_items} mahasiswa)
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
          <div className="modal-panel" style={{ maxWidth: '520px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '16px' }}>
              <h2 style={{ margin: 0, fontSize: '18px', fontWeight: 700 }}>
                {editingItem ? 'Ubah Data Mahasiswa' : 'Tambah Mahasiswa Baru'}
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

            <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                  NIM *
                </label>
                <input
                  type="text"
                  className="input"
                  placeholder="Contoh: A12.2024.00001"
                  value={form.nim}
                  onChange={(e) => setForm({ ...form, nim: e.target.value })}
                  required
                />
                <span style={{ fontSize: '12px', color: 'var(--color-text-secondary)' }}>
                  Pola wajib: huruf kapital + 2 angka, titik, 4 angka, titik, 5 angka.
                </span>
              </div>

              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                  Nama Lengkap *
                </label>
                <input
                  type="text"
                  className="input"
                  value={form.nama}
                  onChange={(e) => setForm({ ...form, nama: e.target.value })}
                  required
                />
              </div>

              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                  Email *
                </label>
                <input
                  type="email"
                  className="input"
                  value={form.email}
                  onChange={(e) => setForm({ ...form, email: e.target.value })}
                  required
                />
              </div>

              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '12px' }}>
                <div>
                  <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                    Angkatan *
                  </label>
                  <input
                    type="number"
                    className="input"
                    min={1990}
                    max={2100}
                    value={form.angkatan}
                    onChange={(e) => setForm({ ...form, angkatan: Number(e.target.value) })}
                    required
                  />
                </div>
                <div>
                  <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                    Status *
                  </label>
                  <select
                    className="select"
                    value={form.status}
                    onChange={(e) => setForm({ ...form, status: e.target.value as StatusMahasiswa })}
                  >
                    <option value="aktif">Aktif</option>
                    <option value="cuti">Cuti</option>
                    <option value="lulus">Lulus</option>
                    <option value="dropout">Dropout</option>
                  </select>
                </div>
              </div>

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px', marginTop: '8px' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => setModalOpen(false)}
                  disabled={isSubmitting}
                >
                  Batal
                </button>
                <button type="submit" className="btn btn-primary" disabled={isSubmitting}>
                  {isSubmitting ? 'Menyimpan...' : editingItem ? 'Simpan Perubahan' : 'Tambah Mahasiswa'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title="Hapus Data Mahasiswa?"
        description={`Anda yakin ingin menghapus mahasiswa ${deleteTarget?.nama ?? ''} (${deleteTarget?.nim ?? ''})?`}
        isPending={deleteMutation.isPending}
        onConfirm={() => {
          void handleConfirmDelete();
        }}
        onCancel={() => setDeleteTarget(null)}
      />
    </Layout>
  );
}
