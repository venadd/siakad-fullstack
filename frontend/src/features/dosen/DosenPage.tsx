import { useState, type FormEvent } from 'react';
import { Pencil, Plus, Search, Trash2, X } from 'lucide-react';
import { Layout } from '../../components/Layout';
import { ConfirmDialog, EmptyState, ErrorState, LoadingState } from '../../components/StateViews';
import {
  useCreateDosen,
  useDeleteDosen,
  useDosenList,
  useUpdateDosen,
} from '../../hooks/useLevel1';
import type { Dosen, UpsertDosenPayload } from '../../types/domain';

const EMPTY_FORM: UpsertDosenPayload = { nip: '', nama: '', email: '' };

export function DosenPage() {
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Dosen | null>(null);
  const [form, setForm] = useState<UpsertDosenPayload>(EMPTY_FORM);
  const [formError, setFormError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Dosen | null>(null);

  const { data, isLoading, isError, error, refetch } = useDosenList({
    page,
    limit: 10,
    search: search.trim() || undefined,
  });

  const createMutation = useCreateDosen();
  const updateMutation = useUpdateDosen();
  const deleteMutation = useDeleteDosen();

  const openCreate = () => {
    setEditing(null);
    setForm(EMPTY_FORM);
    setFormError(null);
    setModalOpen(true);
  };

  const openEdit = (d: Dosen) => {
    setEditing(d);
    setForm({ nip: d.nip, nama: d.nama, email: d.email });
    setFormError(null);
    setModalOpen(true);
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setFormError(null);
    try {
      if (editing) {
        await updateMutation.mutateAsync({ id: editing.id, payload: form });
      } else {
        await createMutation.mutateAsync(form);
      }
      setModalOpen(false);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Gagal menyimpan data dosen.');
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

  return (
    <Layout title="Master Data Dosen" subtitle="Kelola profil dosen pengampu blok Kedokteran">
      <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
        <div
          className="card"
          style={{ display: 'flex', flexWrap: 'wrap', gap: '12px', alignItems: 'center', justifyContent: 'space-between' }}
        >
          <div style={{ position: 'relative', flex: '1 1 240px', maxWidth: '320px' }}>
            <Search
              size={16}
              color="#64748B"
              style={{ position: 'absolute', left: '12px', top: '50%', transform: 'translateY(-50%)' }}
            />
            <input
              type="text"
              className="input"
              style={{ paddingLeft: '36px' }}
              placeholder="Cari NIP, nama, atau email..."
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                setPage(1);
              }}
            />
          </div>
          <button type="button" className="btn btn-primary" onClick={openCreate}>
            <Plus size={16} />
            Tambah Dosen
          </button>
        </div>

        {isLoading && <LoadingState message="Memuat daftar dosen..." />}
        {isError && (
          <ErrorState
            message={error instanceof Error ? error.message : 'Gagal memuat data dosen.'}
            onRetry={() => {
              void refetch();
            }}
          />
        )}
        {!isLoading && !isError && data && data.items.length === 0 && (
          <EmptyState
            title="Data Dosen Kosong"
            description="Belum ada data dosen yang terdaftar atau cocok dengan pencarian."
            actionLabel="Tambah Dosen"
            onAction={openCreate}
          />
        )}
        {!isLoading && !isError && data && data.items.length > 0 && (
          <div className="table-wrapper">
            <table className="data-table">
              <thead>
                <tr>
                  <th>NIP</th>
                  <th>Nama Dosen</th>
                  <th>Email</th>
                  <th style={{ textAlign: 'right' }}>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {data.items.map((d) => (
                  <tr key={d.id}>
                    <td className="tabular-nums" style={{ fontWeight: 600 }}>{d.nip}</td>
                    <td>{d.nama}</td>
                    <td style={{ color: 'var(--color-text-secondary)' }}>{d.email}</td>
                    <td style={{ textAlign: 'right', whiteSpace: 'nowrap' }}>
                      <div style={{ display: 'inline-flex', gap: '8px' }}>
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEdit(d)}>
                          <Pencil size={14} /> Ubah
                        </button>
                        <button type="button" className="btn btn-danger btn-sm" onClick={() => setDeleteTarget(d)}>
                          <Trash2 size={14} /> Hapus
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {modalOpen && (
        <div className="modal-backdrop" role="dialog" aria-modal="true">
          <div className="modal-panel" style={{ maxWidth: '480px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '16px' }}>
              <h2 style={{ margin: 0, fontSize: '18px', fontWeight: 700 }}>
                {editing ? 'Ubah Data Dosen' : 'Tambah Dosen Baru'}
              </h2>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => setModalOpen(false)}>
                <X size={16} />
              </button>
            </div>
            {formError && (
              <div role="alert" style={{ padding: '10px', marginBottom: '12px', borderRadius: '8px', backgroundColor: '#FEF2F2', color: '#991B1B', fontSize: '13px' }}>
                {formError}
              </div>
            )}
            <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>NIP *</label>
                <input className="input" value={form.nip} onChange={(e) => setForm({ ...form, nip: e.target.value })} required />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>Nama *</label>
                <input className="input" value={form.nama} onChange={(e) => setForm({ ...form, nama: e.target.value })} required />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>Email *</label>
                <input type="email" className="input" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} required />
              </div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px', marginTop: '8px' }}>
                <button type="button" className="btn btn-secondary" onClick={() => setModalOpen(false)}>Batal</button>
                <button type="submit" className="btn btn-primary" disabled={createMutation.isPending || updateMutation.isPending}>
                  {editing ? 'Simpan Perubahan' : 'Tambah Dosen'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title="Hapus Data Dosen?"
        description={`Anda yakin ingin menghapus dosen ${deleteTarget?.nama ?? ''}?`}
        isPending={deleteMutation.isPending}
        onConfirm={() => {
          void handleConfirmDelete();
        }}
        onCancel={() => setDeleteTarget(null)}
      />
    </Layout>
  );
}
