import { useState, type FormEvent } from 'react';
import { CalendarClock, Hospital, Play, Plus, Settings2 } from 'lucide-react';
import { Layout } from '../../components/Layout';
import { SearchInput } from '../../components/SearchInput';
import { EmptyState, ErrorState, LoadingState } from '../../components/StateViews';
import { useAuth } from '../../context/AuthContext';
import {
  useCreateDepartemen,
  useCreatePeriode,
  useCreateRumahSakit,
  useGenerateKoas,
  useKoasJadwal,
  useKoasMaster,
  useUpsertKapasitas,
} from '../../hooks/useLevel4a';

export function KoasPage() {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin_akademik';
  const isMahasiswa = user?.role === 'mahasiswa';

  const [tab, setTab] = useState<'jadwal' | 'kuota'>('jadwal');
  const [angkatanFilter, setAngkatanFilter] = useState<string>(isMahasiswa ? '' : '2022');
  const [rsFilter, setRsFilter] = useState('');
  const [periodeFilter, setPeriodeFilter] = useState('');
  const [studentSearch, setStudentSearch] = useState('');
  const [deptFilter, setDeptFilter] = useState('');

  // Generator state
  const [genAngkatan, setGenAngkatan] = useState<number>(2022);
  const [selectedPeriodeIds, setSelectedPeriodeIds] = useState<string[]>([]);
  const [genFeedback, setGenFeedback] = useState<{ type: 'ok' | 'err'; text: string } | null>(null);

  // Quota form state
  const [kapDeptId, setKapDeptId] = useState('');
  const [kapRsId, setKapRsId] = useState('');
  const [kapPeriodeId, setKapPeriodeId] = useState('');
  const [kapKuota, setKapKuota] = useState(3);
  const [masterFeedback, setMasterFeedback] = useState<string | null>(null);

  // Quick add master states
  const [rsForm, setRsForm] = useState({ kode: '', nama: '', kota: '' });
  const [deptForm, setDeptForm] = useState({ kode: '', nama: '', durasi_minggu: 8, wajib: true });
  const [perForm, setPerForm] = useState({ nama_periode: '', tanggal_mulai: '', tanggal_selesai: '' });

  const masterQuery = useKoasMaster();
  const parsedAngkatan = angkatanFilter.trim() ? Number(angkatanFilter) : undefined;
  const jadwalQuery = useKoasJadwal({
    angkatan: !isMahasiswa && Number.isFinite(parsedAngkatan) ? parsedAngkatan : undefined,
    rumah_sakit_id: rsFilter || undefined,
    periode_id: periodeFilter || undefined,
  });

  const generateMutation = useGenerateKoas();
  const upsertKapMutation = useUpsertKapasitas();
  const createRsMutation = useCreateRumahSakit();
  const createDeptMutation = useCreateDepartemen();
  const createPerMutation = useCreatePeriode();

  const master = masterQuery.data;
  const allPeriodes = master?.periode ?? [];

  const togglePeriode = (id: string) => {
    setSelectedPeriodeIds((prev) =>
      prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]
    );
  };

  const handleGenerate = async (e: FormEvent) => {
    e.preventDefault();
    setGenFeedback(null);
    const periodeIDs =
      selectedPeriodeIds.length > 0
        ? selectedPeriodeIds
        : allPeriodes.map((p) => p.id);

    try {
      const res = await generateMutation.mutateAsync({
        angkatan: genAngkatan,
        periode_ids: periodeIDs,
      });
      setAngkatanFilter(String(genAngkatan));
      setGenFeedback({
        type: 'ok',
        text: `Berhasil menjadwalkan ${res.jumlah_mahasiswa} mahasiswa (${res.jumlah_jadwal} penempatan rotasi) tanpa konflik.`,
      });
    } catch (err) {
      setGenFeedback({
        type: 'err',
        text: err instanceof Error ? err.message : 'Gagal menghasilkan jadwal rotasi koas.',
      });
    }
  };

  const handleUpsertKapasitas = async (e: FormEvent) => {
    e.preventDefault();
    setMasterFeedback(null);
    const dId = kapDeptId || master?.departemen[0]?.id || '';
    const rId = kapRsId || master?.rumah_sakit[0]?.id || '';
    const pId = kapPeriodeId || master?.periode[0]?.id || '';
    if (!dId || !rId || !pId) return;
    try {
      await upsertKapMutation.mutateAsync({
        departemen_id: dId,
        rumah_sakit_id: rId,
        periode_id: pId,
        kuota: kapKuota,
      });
      setMasterFeedback('Kuota rotasi berhasil diperbarui.');
    } catch (err) {
      setMasterFeedback(err instanceof Error ? err.message : 'Gagal memperbarui kuota.');
    }
  };

  // Build matrix: unique students -> map[periode_id] -> JadwalRotasiKoasDetail
  const jadwalItems = jadwalQuery.data ?? [];
  const studentsMap = new Map<
    string,
    { nim: string; nama: string; angkatan: number; byPeriode: Record<string, typeof jadwalItems[0]> }
  >();
  for (const row of jadwalItems) {
    let entry = studentsMap.get(row.mahasiswa_id);
    if (!entry) {
      entry = { nim: row.mahasiswa_nim, nama: row.mahasiswa_nama, angkatan: row.angkatan, byPeriode: {} };
      studentsMap.set(row.mahasiswa_id, entry);
    }
    entry.byPeriode[row.periode_id] = row;
  }
  const studentRows = Array.from(studentsMap.entries());
  const qStudent = studentSearch.trim().toLowerCase();
  const filteredStudentRows = studentRows.filter(([, s]) => {
    if (qStudent && !s.nim.toLowerCase().includes(qStudent) && !s.nama.toLowerCase().includes(qStudent)) {
      return false;
    }
    if (deptFilter && !Object.values(s.byPeriode).some((slot) => slot.departemen_id === deptFilter)) {
      return false;
    }
    return true;
  });

  return (
    <Layout
      title="Penjadwalan Rotasi Koas (Level 4A)"
      subtitle="Manajemen kuota rumah sakit jejaring & generator jadwal otomatis berbasis Backtracking CSP"
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
        {isAdmin && (
          <div style={{ display: 'flex', gap: '8px' }}>
            <button
              type="button"
              className={`btn ${tab === 'jadwal' ? 'btn-primary' : 'btn-secondary'}`}
              onClick={() => setTab('jadwal')}
            >
              <CalendarClock size={16} />
              Matriks Jadwal & Generator
            </button>
            <button
              type="button"
              className={`btn ${tab === 'kuota' ? 'btn-primary' : 'btn-secondary'}`}
              onClick={() => setTab('kuota')}
            >
              <Settings2 size={16} />
              Master & Kuota Rumah Sakit
            </button>
          </div>
        )}

        {tab === 'jadwal' && (
          <>
            {isAdmin && (
              <form onSubmit={handleGenerate} className="card" style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '10px' }}>
                  <div>
                    <h2 style={{ margin: 0, fontSize: '16px', fontWeight: 700 }}>Generator Jadwal Rotasi Otomatis</h2>
                    <p style={{ margin: 0, fontSize: '13px', color: 'var(--color-text-secondary)' }}>
                      Menempatkan seluruh mahasiswa aktif pada angkatan terpilih ke semua departemen wajib tepat 1x tanpa bentrok tanggal/kuota.
                    </p>
                  </div>
                  <button type="submit" className="btn btn-primary" disabled={generateMutation.isPending}>
                    <Play size={16} />
                    {generateMutation.isPending ? 'Memproses CSP...' : 'Generate Jadwal Koas'}
                  </button>
                </div>

                <div style={{ display: 'grid', gridTemplateColumns: '180px 1fr', gap: '16px', alignItems: 'start' }}>
                  <div>
                    <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>
                      Angkatan Koas *
                    </label>
                    <input
                      type="number"
                      className="input tabular-nums"
                      value={genAngkatan}
                      onChange={(e) => setGenAngkatan(Number(e.target.value))}
                      required
                    />
                  </div>
                  <div>
                    <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '6px' }}>
                      Periode Rotasi (Kosongkan untuk pilih semua periode tersedia)
                    </label>
                    <div style={{ display: 'flex', flexWrap: 'wrap', gap: '10px' }}>
                      {allPeriodes.map((p) => (
                        <label
                          key={p.id}
                          style={{
                            display: 'inline-flex',
                            alignItems: 'center',
                            gap: '6px',
                            padding: '6px 10px',
                            borderRadius: '8px',
                            border: '1px solid var(--color-border)',
                            backgroundColor: '#F8FAFC',
                            fontSize: '13px',
                            cursor: 'pointer',
                          }}
                        >
                          <input
                            type="checkbox"
                            checked={selectedPeriodeIds.includes(p.id)}
                            onChange={() => togglePeriode(p.id)}
                          />
                          <span>{p.nama_periode}</span>
                        </label>
                      ))}
                    </div>
                  </div>
                </div>

                {genFeedback && (
                  <div
                    role="alert"
                    style={{
                      padding: '10px 14px',
                      borderRadius: '8px',
                      backgroundColor: genFeedback.type === 'ok' ? '#DCFCE7' : '#FEF2F2',
                      border: `1px solid ${genFeedback.type === 'ok' ? '#86EFAC' : '#FECACA'}`,
                      color: genFeedback.type === 'ok' ? '#166534' : '#991B1B',
                      fontSize: '13px',
                    }}
                  >
                    {genFeedback.text}
                  </div>
                )}
              </form>
            )}

            <div className="card" style={{ display: 'flex', flexWrap: 'wrap', gap: '12px', alignItems: 'flex-end' }}>
              {!isMahasiswa && (
                <>
                  <div style={{ flex: '1 1 220px', maxWidth: '280px' }}>
                    <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Cari Mahasiswa Koas</label>
                    <SearchInput
                      value={studentSearch}
                      onChange={setStudentSearch}
                      placeholder="Cari NIM atau nama koas..."
                      minWidth="180px"
                      maxWidth="280px"
                    />
                  </div>
                  <div>
                    <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Filter Angkatan</label>
                    <input
                      type="number"
                      className="input tabular-nums"
                      style={{ width: '130px' }}
                      placeholder="Semua"
                      value={angkatanFilter}
                      onChange={(e) => setAngkatanFilter(e.target.value)}
                    />
                  </div>
                </>
              )}
              <div>
                <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Filter Rumah Sakit</label>
                <select className="select" style={{ minWidth: '200px' }} value={rsFilter} onChange={(e) => setRsFilter(e.target.value)}>
                  <option value="">Semua Rumah Sakit</option>
                  {(master?.rumah_sakit ?? []).map((rs) => (
                    <option key={rs.id} value={rs.id}>{rs.kode} — {rs.nama}</option>
                  ))}
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Filter Departemen</label>
                <select className="select" style={{ minWidth: '180px' }} value={deptFilter} onChange={(e) => setDeptFilter(e.target.value)}>
                  <option value="">Semua Departemen</option>
                  {(master?.departemen ?? []).map((d) => (
                    <option key={d.id} value={d.id}>{d.kode} — {d.nama}</option>
                  ))}
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Filter Periode</label>
                <select className="select" style={{ minWidth: '180px' }} value={periodeFilter} onChange={(e) => setPeriodeFilter(e.target.value)}>
                  <option value="">Semua Periode</option>
                  {allPeriodes.map((p) => (
                    <option key={p.id} value={p.id}>{p.nama_periode}</option>
                  ))}
                </select>
              </div>
            </div>

            {jadwalQuery.isLoading && <LoadingState message="Memuat matriks jadwal rotasi koas..." />}
            {jadwalQuery.isError && (
              <ErrorState
                message={jadwalQuery.error instanceof Error ? jadwalQuery.error.message : 'Gagal memuat jadwal koas.'}
                onRetry={() => {
                  void jadwalQuery.refetch();
                }}
              />
            )}
            {!jadwalQuery.isLoading && !jadwalQuery.isError && filteredStudentRows.length === 0 && (
              <EmptyState
                title={studentRows.length === 0 ? 'Belum Ada Jadwal Rotasi Koas' : 'Mahasiswa Koas Tidak Ditemukan'}
                description={
                  studentRows.length === 0
                    ? 'Jalankan generator jadwal rotasi koas di atas atau sesuaikan filter pencarian.'
                    : 'Tidak ada jadwal mahasiswa koas yang cocok dengan pencarian atau filter departemen.'
                }
              />
            )}
            {!jadwalQuery.isLoading && !jadwalQuery.isError && filteredStudentRows.length > 0 && (
              <div className="table-wrapper">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Mahasiswa</th>
                      {allPeriodes.map((p) => (
                        <th key={p.id}>
                          <div>{p.nama_periode}</div>
                          <div style={{ fontSize: '11px', fontWeight: 500, textTransform: 'none' }}>
                            {p.tanggal_mulai.slice(0, 10)} s/d {p.tanggal_selesai.slice(0, 10)}
                          </div>
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {filteredStudentRows.map(([mhsId, s]) => (
                      <tr key={mhsId}>
                        <td style={{ minWidth: '180px' }}>
                          <div className="tabular-nums" style={{ fontWeight: 700 }}>{s.nim}</div>
                          <div style={{ fontSize: '13px' }}>{s.nama}</div>
                          <div style={{ fontSize: '12px', color: 'var(--color-text-secondary)' }}>Angkatan {s.angkatan}</div>
                        </td>
                        {allPeriodes.map((p) => {
                          const slot = s.byPeriode[p.id];
                          return (
                            <td key={p.id} style={{ minWidth: '170px' }}>
                              {slot ? (
                                <div
                                  style={{
                                    padding: '8px 10px',
                                    borderRadius: '8px',
                                    backgroundColor: 'var(--color-primary-light)',
                                    border: '1px solid #BFDBFE',
                                  }}
                                >
                                  <div style={{ fontWeight: 700, fontSize: '13px', color: 'var(--color-primary)' }}>
                                    {slot.departemen_kode} — {slot.departemen_nama}
                                  </div>
                                  <div style={{ fontSize: '12px', color: 'var(--color-text-primary)', marginTop: '2px', display: 'flex', alignItems: 'center', gap: '4px' }}>
                                    <Hospital size={12} /> {slot.rumah_sakit_nama}
                                  </div>
                                </div>
                              ) : (
                                <span style={{ fontSize: '12px', color: 'var(--color-text-muted)' }}>-</span>
                              )}
                            </td>
                          );
                        })}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )}

        {tab === 'kuota' && isAdmin && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
            {masterQuery.isLoading && <LoadingState message="Memuat master & kuota koas..." />}
            {masterQuery.isError && (
              <ErrorState
                message="Gagal memuat data master koas."
                onRetry={() => {
                  void masterQuery.refetch();
                }}
              />
            )}

            {master && (
              <>
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: '16px' }}>
                  <form
                    className="card"
                    style={{ display: 'flex', flexDirection: 'column', gap: '10px' }}
                    onSubmit={async (e) => {
                      e.preventDefault();
                      await createRsMutation.mutateAsync(rsForm);
                      setRsForm({ kode: '', nama: '', kota: '' });
                    }}
                  >
                    <h3 style={{ margin: 0, fontSize: '15px', fontWeight: 700 }}>Tambah Rumah Sakit</h3>
                    <input className="input" placeholder="Kode (mis. RS-04)" value={rsForm.kode} onChange={(e) => setRsForm({ ...rsForm, kode: e.target.value })} required />
                    <input className="input" placeholder="Nama Rumah Sakit" value={rsForm.nama} onChange={(e) => setRsForm({ ...rsForm, nama: e.target.value })} required />
                    <input className="input" placeholder="Kota" value={rsForm.kota} onChange={(e) => setRsForm({ ...rsForm, kota: e.target.value })} required />
                    <button type="submit" className="btn btn-secondary btn-sm" disabled={createRsMutation.isPending}>
                      <Plus size={14} /> Simpan RS
                    </button>
                  </form>

                  <form
                    className="card"
                    style={{ display: 'flex', flexDirection: 'column', gap: '10px' }}
                    onSubmit={async (e) => {
                      e.preventDefault();
                      await createDeptMutation.mutateAsync(deptForm);
                      setDeptForm({ kode: '', nama: '', durasi_minggu: 8, wajib: true });
                    }}
                  >
                    <h3 style={{ margin: 0, fontSize: '15px', fontWeight: 700 }}>Tambah Departemen Klinik</h3>
                    <input className="input" placeholder="Kode (mis. DEPT-JWA)" value={deptForm.kode} onChange={(e) => setDeptForm({ ...deptForm, kode: e.target.value })} required />
                    <input className="input" placeholder="Nama Departemen" value={deptForm.nama} onChange={(e) => setDeptForm({ ...deptForm, nama: e.target.value })} required />
                    <div style={{ display: 'flex', gap: '10px', alignItems: 'center' }}>
                      <input type="number" className="input" min={1} value={deptForm.durasi_minggu} onChange={(e) => setDeptForm({ ...deptForm, durasi_minggu: Number(e.target.value) })} required />
                      <label style={{ display: 'inline-flex', alignItems: 'center', gap: '4px', fontSize: '13px', whiteSpace: 'nowrap' }}>
                        <input type="checkbox" checked={deptForm.wajib} onChange={(e) => setDeptForm({ ...deptForm, wajib: e.target.checked })} /> Wajib
                      </label>
                    </div>
                    <button type="submit" className="btn btn-secondary btn-sm" disabled={createDeptMutation.isPending}>
                      <Plus size={14} /> Simpan Departemen
                    </button>
                  </form>

                  <form
                    className="card"
                    style={{ display: 'flex', flexDirection: 'column', gap: '10px' }}
                    onSubmit={async (e) => {
                      e.preventDefault();
                      await createPerMutation.mutateAsync(perForm);
                      setPerForm({ nama_periode: '', tanggal_mulai: '', tanggal_selesai: '' });
                    }}
                  >
                    <h3 style={{ margin: 0, fontSize: '15px', fontWeight: 700 }}>Tambah Periode Rotasi</h3>
                    <input className="input" placeholder="Nama Periode" value={perForm.nama_periode} onChange={(e) => setPerForm({ ...perForm, nama_periode: e.target.value })} required />
                    <input type="date" className="input" value={perForm.tanggal_mulai} onChange={(e) => setPerForm({ ...perForm, tanggal_mulai: e.target.value })} required />
                    <input type="date" className="input" value={perForm.tanggal_selesai} onChange={(e) => setPerForm({ ...perForm, tanggal_selesai: e.target.value })} required />
                    <button type="submit" className="btn btn-secondary btn-sm" disabled={createPerMutation.isPending}>
                      <Plus size={14} /> Simpan Periode
                    </button>
                  </form>
                </div>

                <form onSubmit={handleUpsertKapasitas} className="card" style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
                  <h3 style={{ margin: 0, fontSize: '16px', fontWeight: 700 }}>Atur Kuota Rotasi Per Slot</h3>
                  <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: '10px', alignItems: 'end' }}>
                    <div>
                      <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Departemen</label>
                      <select className="select" value={kapDeptId || master.departemen[0]?.id || ''} onChange={(e) => setKapDeptId(e.target.value)}>
                        {master.departemen.map((d) => <option key={d.id} value={d.id}>{d.kode} — {d.nama}</option>)}
                      </select>
                    </div>
                    <div>
                      <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Rumah Sakit</label>
                      <select className="select" value={kapRsId || master.rumah_sakit[0]?.id || ''} onChange={(e) => setKapRsId(e.target.value)}>
                        {master.rumah_sakit.map((r) => <option key={r.id} value={r.id}>{r.kode} — {r.nama}</option>)}
                      </select>
                    </div>
                    <div>
                      <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Periode</label>
                      <select className="select" value={kapPeriodeId || master.periode[0]?.id || ''} onChange={(e) => setKapPeriodeId(e.target.value)}>
                        {master.periode.map((p) => <option key={p.id} value={p.id}>{p.nama_periode}</option>)}
                      </select>
                    </div>
                    <div>
                      <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>Kuota Mahasiswa</label>
                      <input type="number" className="input tabular-nums" min={0} value={kapKuota} onChange={(e) => setKapKuota(Number(e.target.value))} required />
                    </div>
                    <button type="submit" className="btn btn-primary" disabled={upsertKapMutation.isPending}>
                      Simpan Kuota
                    </button>
                  </div>
                  {masterFeedback && <div style={{ fontSize: '13px', color: 'var(--color-primary)', fontWeight: 600 }}>{masterFeedback}</div>}
                </form>

                {master.kapasitas.length === 0 ? (
                  <EmptyState title="Belum Ada Kuota Rotasi" description="Tambahkan kuota kapasitas untuk kombinasi departemen, rumah sakit, dan periode." />
                ) : (
                  <div className="table-wrapper">
                    <table className="data-table">
                      <thead>
                        <tr>
                          <th>Periode</th>
                          <th>Departemen Klinik</th>
                          <th>Rumah Sakit</th>
                          <th>Kuota</th>
                        </tr>
                      </thead>
                      <tbody>
                        {master.kapasitas.map((k) => (
                          <tr key={k.id}>
                            <td style={{ fontWeight: 600 }}>{k.periode_nama}</td>
                            <td>{k.departemen_kode} — {k.departemen_nama}</td>
                            <td>{k.rumah_sakit_kode} — {k.rumah_sakit_nama}</td>
                            <td className="tabular-nums" style={{ fontWeight: 700 }}>{k.kuota}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </>
            )}
          </div>
        )}
      </div>
    </Layout>
  );
}
