import { useState, type FormEvent } from 'react';
import {
  AlertCircle,
  CheckCircle2,
  History,
  Lock,
  RotateCcw,
  Save,
  ShieldAlert,
  X,
} from 'lucide-react';
import { Layout } from '../../components/Layout';
import { SearchInput } from '../../components/SearchInput';
import { EmptyState, ErrorState, LoadingState } from '../../components/StateViews';
import { useAuth } from '../../context/AuthContext';
import { useBlokList, useTahunAkademikList } from '../../hooks/useLevel1';
import { useBlokDosenList } from '../../hooks/useLevel2';
import {
  useAuditLogs,
  useLockNilai,
  usePesertaBlok,
  useUpsertNilai,
} from '../../hooks/useLevel3';
import type {
  KomponenNilaiDetail,
  PesertaBlokRow,
  StatusKelulusan,
} from '../../types/domain';

const STATUS_BADGE: Record<StatusKelulusan, { bg: string; fg: string; label: string }> = {
  BELUM_DINILAI: { bg: '#F1F5F9', fg: '#475569', label: 'Belum Dinilai' },
  LULUS: { bg: '#DCFCE7', fg: '#166534', label: 'Lulus' },
  TIDAK_LULUS: { bg: '#FEE2E2', fg: '#991B1B', label: 'Tidak Lulus' },
};

export function PenilaianPage() {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin_akademik';

  const dosenAssignments = useBlokDosenList({});
  const allBloks = useBlokList({ page: 1, limit: 100 });
  const allTA = useTahunAkademikList({ page: 1, limit: 20 });

  const [selectedBlokId, setSelectedBlokId] = useState('');
  const [selectedTaId, setSelectedTaId] = useState('');
  const [pesertaSearch, setPesertaSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState<'' | StatusKelulusan>('');

  // Draft values keyed by `${krsBlokID}:${blokKomponenID}`
  const [cellDrafts, setCellDrafts] = useState<Record<string, string>>({});
  const [cellErrors, setCellErrors] = useState<Record<string, string>>({});
  const [feedback, setFeedback] = useState<{ type: 'ok' | 'err'; text: string } | null>(null);

  // Modals
  const [remedialTarget, setRemedialTarget] = useState<{
    row: PesertaBlokRow;
    komp: KomponenNilaiDetail;
  } | null>(null);
  const [remedialScore, setRemedialScore] = useState('');
  const [remedialErr, setRemedialErr] = useState<string | null>(null);

  const [overrideTarget, setOverrideTarget] = useState<{
    row: PesertaBlokRow;
    komp: KomponenNilaiDetail;
  } | null>(null);
  const [overrideTipe, setOverrideTipe] = useState<'awal' | 'remedial'>('awal');
  const [overrideScore, setOverrideScore] = useState('');
  const [overrideAlasan, setOverrideAlasan] = useState('');
  const [overrideErr, setOverrideErr] = useState<string | null>(null);

  const [auditKrsId, setAuditKrsId] = useState<string | null>(null);

  const activeTaId =
    selectedTaId ||
    allTA.data?.items.find((t) => t.is_aktif)?.id ||
    allTA.data?.items[0]?.id ||
    '';

  const availableBloks = isAdmin
    ? (allBloks.data?.items ?? []).map((b) => ({ id: b.id, kode: b.kode, nama: b.nama }))
    : (dosenAssignments.data ?? [])
        .filter((a) => !activeTaId || a.tahun_akademik_id === activeTaId)
        .map((a) => ({ id: a.blok_id, kode: a.blok_kode, nama: a.blok_nama }));

  const activeBlokId = selectedBlokId || availableBloks[0]?.id || '';

  const pesertaQuery = usePesertaBlok(activeBlokId, activeTaId);
  const upsertMutation = useUpsertNilai();
  const lockMutation = useLockNilai();
  const auditLogsQuery = useAuditLogs(auditKrsId);

  const getCellValue = (krsBlokId: string, komp: KomponenNilaiDetail): string => {
    const key = `${krsBlokId}:${komp.blok_komponen_id}`;
    if (key in cellDrafts) return cellDrafts[key];
    return komp.nilai_awal !== undefined && komp.nilai_awal !== null
      ? String(komp.nilai_awal)
      : '';
  };

  const handleCellChange = (krsBlokId: string, blokKomponenId: string, raw: string) => {
    const key = `${krsBlokId}:${blokKomponenId}`;
    setCellDrafts((prev) => ({ ...prev, [key]: raw }));

    if (raw.trim() === '') {
      setCellErrors((prev) => ({ ...prev, [key]: 'Nilai wajib diisi (0–100)' }));
      return;
    }
    const num = Number(raw);
    if (!Number.isFinite(num) || num < 0 || num > 100) {
      setCellErrors((prev) => ({ ...prev, [key]: 'Rentang harus 0–100' }));
    } else {
      setCellErrors((prev) => {
        const next = { ...prev };
        delete next[key];
        return next;
      });
    }
  };

  const handleSaveCell = async (row: PesertaBlokRow, komp: KomponenNilaiDetail) => {
    const key = `${row.krs_blok_id}:${komp.blok_komponen_id}`;
    const raw = getCellValue(row.krs_blok_id, komp).trim();
    const num = Number(raw);

    if (raw === '' || !Number.isFinite(num) || num < 0 || num > 100) {
      setCellErrors((prev) => ({ ...prev, [key]: 'Masukkan angka 0–100 yang valid' }));
      return;
    }

    setFeedback(null);
    try {
      await upsertMutation.mutateAsync({
        krsBlokId: row.krs_blok_id,
        mode: 'normal',
        payload: {
          blok_komponen_id: komp.blok_komponen_id,
          tipe: 'awal',
          nilai: num,
          version: komp.version,
        },
      });
      setCellDrafts((prev) => {
        const next = { ...prev };
        delete next[key];
        return next;
      });
      setFeedback({ type: 'ok', text: `Nilai ${komp.nama_komponen} untuk ${row.nama} berhasil disimpan.` });
    } catch (err) {
      setFeedback({
        type: 'err',
        text: err instanceof Error ? err.message : 'Gagal menyimpan nilai.',
      });
    }
  };

  const handleSubmitRemedial = async (e: FormEvent) => {
    e.preventDefault();
    if (!remedialTarget) return;
    setRemedialErr(null);

    const num = Number(remedialScore);
    if (!Number.isFinite(num) || num < 0 || num > 100) {
      setRemedialErr('Nilai remedial wajib berada pada rentang 0–100.');
      return;
    }

    try {
      await upsertMutation.mutateAsync({
        krsBlokId: remedialTarget.row.krs_blok_id,
        mode: 'remedial',
        payload: {
          blok_komponen_id: remedialTarget.komp.blok_komponen_id,
          tipe: 'remedial',
          nilai: num,
          version: remedialTarget.komp.version,
        },
      });
      setRemedialTarget(null);
      setRemedialScore('');
      setFeedback({ type: 'ok', text: 'Nilai remedial berhasil disimpan (efektif maks. 70.00).' });
    } catch (err) {
      setRemedialErr(err instanceof Error ? err.message : 'Gagal menyimpan nilai remedial.');
    }
  };

  const handleSubmitOverride = async (e: FormEvent) => {
    e.preventDefault();
    if (!overrideTarget) return;
    setOverrideErr(null);

    const num = Number(overrideScore);
    if (!Number.isFinite(num) || num < 0 || num > 100) {
      setOverrideErr('Nilai wajib berada pada rentang 0–100.');
      return;
    }
    if (!overrideAlasan.trim()) {
      setOverrideErr('Alasan tertulis wajib diisi untuk ADMIN_OVERRIDE.');
      return;
    }

    try {
      await upsertMutation.mutateAsync({
        krsBlokId: overrideTarget.row.krs_blok_id,
        mode: 'override',
        payload: {
          blok_komponen_id: overrideTarget.komp.blok_komponen_id,
          tipe: overrideTipe,
          nilai: num,
          version: overrideTarget.komp.version,
          alasan: overrideAlasan.trim(),
        },
      });
      setOverrideTarget(null);
      setOverrideAlasan('');
      setFeedback({ type: 'ok', text: 'ADMIN_OVERRIDE berhasil diterapkan dan dicatat di audit log.' });
    } catch (err) {
      setOverrideErr(err instanceof Error ? err.message : 'Gagal melakukan override nilai.');
    }
  };

  const handleLockRow = async (row: PesertaBlokRow) => {
    setFeedback(null);
    try {
      await lockMutation.mutateAsync({ krsBlokId: row.krs_blok_id, version: row.krs_version });
      setFeedback({ type: 'ok', text: `Nilai blok untuk ${row.nama} berhasil dikunci.` });
    } catch (err) {
      setFeedback({
        type: 'err',
        text: err instanceof Error ? err.message : 'Gagal mengunci nilai.',
      });
    }
  };

  const components = pesertaQuery.data?.blok.komponen ?? [];
  const peserta = pesertaQuery.data?.peserta ?? [];
  const qPeserta = pesertaSearch.trim().toLowerCase();
  const filteredPeserta = peserta.filter((row) => {
    if (statusFilter && row.status !== statusFilter) return false;
    if (!qPeserta) return true;
    return (
      row.nim.toLowerCase().includes(qPeserta) ||
      row.nama.toLowerCase().includes(qPeserta)
    );
  });

  return (
    <Layout
      title="Penilaian Multi-Komponen & Remedial"
      subtitle="Input nilai komponen (0–100), remedial (cap 70), penguncian, dan audit log"
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
        <div
          className="card"
          style={{ display: 'flex', flexWrap: 'wrap', gap: '12px', alignItems: 'flex-end' }}
        >
          <div style={{ flex: '1 1 220px' }}>
            <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>
              Tahun Akademik
            </label>
            <select
              className="select"
              value={activeTaId}
              onChange={(e) => {
                setSelectedTaId(e.target.value);
                setSelectedBlokId('');
              }}
            >
              {(allTA.data?.items ?? []).map((ta) => (
                <option key={ta.id} value={ta.id}>
                  {ta.kode} {ta.is_aktif ? '(Aktif)' : ''}
                </option>
              ))}
            </select>
          </div>

          <div style={{ flex: '2 1 280px' }}>
            <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>
              Blok Kurikulum
            </label>
            <select
              className="select"
              value={activeBlokId}
              onChange={(e) => setSelectedBlokId(e.target.value)}
            >
              {availableBloks.length === 0 && <option value="">Tidak ada blok tersedia</option>}
              {availableBloks.map((b) => (
                <option key={b.id} value={b.id}>
                  {b.kode} — {b.nama}
                </option>
              ))}
            </select>
          </div>
        </div>

        {feedback && (
          <div
            role="alert"
            style={{
              padding: '12px 16px',
              borderRadius: '8px',
              backgroundColor: feedback.type === 'ok' ? '#DCFCE7' : '#FEF2F2',
              border: `1px solid ${feedback.type === 'ok' ? '#86EFAC' : '#FECACA'}`,
              color: feedback.type === 'ok' ? '#166534' : '#991B1B',
              fontSize: '14px',
            }}
          >
            {feedback.text}
          </div>
        )}

        {!activeBlokId && !dosenAssignments.isLoading && !allBloks.isLoading && !allTA.isLoading && (
          <EmptyState
            title="Belum Ada Penugasan Blok"
            description="Anda belum ditugaskan pada blok manapun untuk tahun akademik terpilih."
          />
        )}

        {activeBlokId && pesertaQuery.isLoading && (
          <LoadingState message="Memuat matriks peserta dan nilai komponen..." />
        )}

        {activeBlokId && pesertaQuery.isError && (
          <ErrorState
            message={
              pesertaQuery.error instanceof Error
                ? pesertaQuery.error.message
                : 'Gagal memuat peserta blok.'
            }
            onRetry={() => {
              void pesertaQuery.refetch();
            }}
          />
        )}

        {activeBlokId && !pesertaQuery.isLoading && !pesertaQuery.isError && peserta.length === 0 && (
          <EmptyState
            title="Belum Ada Mahasiswa Peserta Blok"
            description="Belum ada mahasiswa yang mendaftarkan blok ini pada tahun akademik terpilih."
          />
        )}

        {activeBlokId && !pesertaQuery.isLoading && !pesertaQuery.isError && peserta.length > 0 && (
          <>
            <div
              className="card"
              style={{ display: 'flex', flexWrap: 'wrap', gap: '12px', alignItems: 'center', justifyContent: 'space-between' }}
            >
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: '10px', flex: '1 1 340px' }}>
                <SearchInput
                  value={pesertaSearch}
                  onChange={setPesertaSearch}
                  placeholder="Cari NIM atau nama peserta..."
                />
                <select
                  className="select"
                  style={{ width: '180px' }}
                  aria-label="Filter status kelulusan"
                  value={statusFilter}
                  onChange={(e) => setStatusFilter(e.target.value as '' | StatusKelulusan)}
                >
                  <option value="">Semua Status</option>
                  <option value="BELUM_DINILAI">Belum Dinilai</option>
                  <option value="LULUS">Lulus</option>
                  <option value="TIDAK_LULUS">Tidak Lulus</option>
                </select>
              </div>
              <span className="tabular-nums" style={{ fontSize: '13px', color: 'var(--color-text-secondary)' }}>
                Menampilkan {filteredPeserta.length} dari {peserta.length} peserta
              </span>
            </div>

            {filteredPeserta.length === 0 ? (
              <EmptyState
                title="Peserta Tidak Ditemukan"
                description="Tidak ada mahasiswa peserta blok yang cocok dengan pencarian atau filter status."
              />
            ) : (
              <div className="table-wrapper">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Mahasiswa</th>
                      {components.map((c) => (
                        <th key={c.id}>
                          <div>{c.nama_komponen}</div>
                          <div style={{ fontSize: '11px', fontWeight: 500, textTransform: 'none' }}>
                            Bobot {c.bobot}% · Min {c.nilai_minimal_lulus}
                          </div>
                        </th>
                      ))}
                      <th>Nilai Akhir</th>
                      <th>Status</th>
                      <th style={{ textAlign: 'right' }}>Kunci & Log</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filteredPeserta.map((row) => {
                  const statusCfg = STATUS_BADGE[row.status];
                  return (
                    <tr key={row.krs_blok_id}>
                      <td style={{ minWidth: '180px' }}>
                        <div className="tabular-nums" style={{ fontWeight: 700 }}>{row.nim}</div>
                        <div style={{ fontSize: '13px' }}>{row.nama}</div>
                        <div style={{ fontSize: '12px', color: 'var(--color-text-secondary)' }}>
                          Attempt #{row.attempt_ke}
                        </div>
                      </td>

                      {row.komponen_nilai.map((komp) => {
                        const cellKey = `${row.krs_blok_id}:${komp.blok_komponen_id}`;
                        const errText = cellErrors[cellKey];
                        const valStr = getCellValue(row.krs_blok_id, komp);
                        const eff = komp.nilai_efektif;
                        const hasEff = eff !== undefined && eff !== null;
                        const passedComp = hasEff && eff >= komp.nilai_minimal_lulus;
                        const canRemedial =
                          !row.is_locked &&
                          komp.nilai_awal !== undefined &&
                          komp.nilai_awal !== null &&
                          komp.nilai_awal < komp.nilai_minimal_lulus &&
                          (komp.nilai_remedial === undefined || komp.nilai_remedial === null);

                        return (
                          <td key={komp.blok_komponen_id} style={{ minWidth: '185px' }}>
                            <div style={{ display: 'flex', gap: '6px', alignItems: 'center' }}>
                              <input
                                type="number"
                                step="0.01"
                                min={0}
                                max={100}
                                className="input tabular-nums"
                                style={{
                                  width: '86px',
                                  padding: '6px 8px',
                                  borderColor: errText ? '#DC2626' : undefined,
                                }}
                                disabled={row.is_locked}
                                value={valStr}
                                onChange={(e) =>
                                  handleCellChange(row.krs_blok_id, komp.blok_komponen_id, e.target.value)
                                }
                              />
                              {!row.is_locked && (
                                <button
                                  type="button"
                                  title="Simpan Nilai Awal"
                                  className="btn btn-primary btn-sm"
                                  disabled={Boolean(errText) || upsertMutation.isPending}
                                  onClick={() => {
                                    void handleSaveCell(row, komp);
                                  }}
                                >
                                  <Save size={13} />
                                </button>
                              )}
                              {row.is_locked && isAdmin && (
                                <button
                                  type="button"
                                  title="Admin Override"
                                  className="btn btn-secondary btn-sm"
                                  onClick={() => {
                                    setOverrideTarget({ row, komp });
                                    setOverrideTipe('awal');
                                    setOverrideScore(
                                      komp.nilai_awal !== undefined && komp.nilai_awal !== null
                                        ? String(komp.nilai_awal)
                                        : ''
                                    );
                                    setOverrideAlasan('');
                                    setOverrideErr(null);
                                  }}
                                >
                                  <ShieldAlert size={13} />
                                </button>
                              )}
                            </div>

                            {errText && (
                              <div style={{ fontSize: '11px', color: '#DC2626', marginTop: '4px' }}>
                                {errText}
                              </div>
                            )}

                            {hasEff && (
                              <div style={{ marginTop: '6px', display: 'flex', flexDirection: 'column', gap: '4px' }}>
                                <span
                                  className="tabular-nums"
                                  style={{
                                    display: 'inline-flex',
                                    alignItems: 'center',
                                    gap: '4px',
                                    fontSize: '11px',
                                    fontWeight: 600,
                                    color: passedComp ? '#166534' : '#991B1B',
                                  }}
                                >
                                  {passedComp ? <CheckCircle2 size={12} /> : <AlertCircle size={12} />}
                                  Efektif: {eff.toFixed(2)} ({passedComp ? 'Lulus' : `< ${komp.nilai_minimal_lulus}`})
                                </span>

                                {komp.nilai_remedial !== undefined && komp.nilai_remedial !== null && (
                                  <span style={{ fontSize: '11px', color: 'var(--color-text-secondary)' }}>
                                    Remedial: {komp.nilai_remedial.toFixed(2)} (cap 70)
                                  </span>
                                )}

                                {canRemedial && (
                                  <button
                                    type="button"
                                    className="btn btn-secondary btn-sm"
                                    style={{ alignSelf: 'flex-start', padding: '3px 8px', fontSize: '11px' }}
                                    onClick={() => {
                                      setRemedialTarget({ row, komp });
                                      setRemedialScore('');
                                      setRemedialErr(null);
                                    }}
                                  >
                                    <RotateCcw size={11} /> Input Remedial
                                  </button>
                                )}
                              </div>
                            )}
                          </td>
                        );
                      })}

                      <td className="tabular-nums" style={{ whiteSpace: 'nowrap', fontWeight: 700 }}>
                        {row.nilai_akhir !== undefined && row.nilai_akhir !== null
                          ? `${row.nilai_akhir.toFixed(2)} (${row.nilai_huruf ?? '-'})`
                          : '-'}
                      </td>

                      <td>
                        <span
                          style={{
                            padding: '3px 10px',
                            borderRadius: '999px',
                            fontSize: '12px',
                            fontWeight: 600,
                            backgroundColor: statusCfg.bg,
                            color: statusCfg.fg,
                            whiteSpace: 'nowrap',
                          }}
                        >
                          {statusCfg.label}
                        </span>
                        {row.is_locked && (
                          <div style={{ marginTop: '4px', fontSize: '11px', color: '#D97706', fontWeight: 600, display: 'inline-flex', alignItems: 'center', gap: '4px' }}>
                            <Lock size={11} /> Terkunci
                          </div>
                        )}
                      </td>

                      <td style={{ textAlign: 'right', whiteSpace: 'nowrap' }}>
                        <div style={{ display: 'inline-flex', gap: '6px' }}>
                          {isAdmin && !row.is_locked && (
                            <button
                              type="button"
                              className="btn btn-secondary btn-sm"
                              disabled={lockMutation.isPending}
                              onClick={() => {
                                void handleLockRow(row);
                              }}
                            >
                              <Lock size={13} /> Kunci
                            </button>
                          )}
                          <button
                            type="button"
                            className="btn btn-secondary btn-sm"
                            onClick={() => setAuditKrsId(row.krs_blok_id)}
                          >
                            <History size={13} /> Audit
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )}
      </div>

      {remedialTarget && (
        <div className="modal-backdrop" role="dialog" aria-modal="true">
          <div className="modal-panel" style={{ maxWidth: '460px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
              <h2 style={{ margin: 0, fontSize: '18px', fontWeight: 700 }}>
                Input Remedial ({remedialTarget.komp.nama_komponen})
              </h2>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => setRemedialTarget(null)}>
                <X size={16} />
              </button>
            </div>
            <p style={{ margin: '0 0 12px', fontSize: '13px', color: 'var(--color-text-secondary)' }}>
              Mahasiswa: <strong>{remedialTarget.row.nama}</strong>. Nilai efektif hasil remedial otomatis dibatasi maksimal <strong>70.00</strong> dan hanya dapat diinput 1 kali.
            </p>
            {remedialErr && (
              <div role="alert" style={{ padding: '8px 10px', marginBottom: '10px', borderRadius: '8px', backgroundColor: '#FEF2F2', color: '#991B1B', fontSize: '13px' }}>
                {remedialErr}
              </div>
            )}
            <form onSubmit={handleSubmitRemedial} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>
                  Nilai Remedial (0–100) *
                </label>
                <input
                  type="number"
                  step="0.01"
                  min={0}
                  max={100}
                  className="input tabular-nums"
                  value={remedialScore}
                  onChange={(e) => setRemedialScore(e.target.value)}
                  required
                />
                {remedialScore !== '' && Number.isFinite(Number(remedialScore)) && (
                  <div style={{ fontSize: '12px', color: 'var(--color-primary)', marginTop: '4px' }}>
                    Pratinjau nilai efektif: <strong>{Math.min(Number(remedialScore), 70).toFixed(2)}</strong>
                  </div>
                )}
              </div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '8px' }}>
                <button type="button" className="btn btn-secondary" onClick={() => setRemedialTarget(null)}>Batal</button>
                <button type="submit" className="btn btn-primary" disabled={upsertMutation.isPending}>
                  Simpan Remedial
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {overrideTarget && (
        <div className="modal-backdrop" role="dialog" aria-modal="true">
          <div className="modal-panel" style={{ maxWidth: '480px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
              <h2 style={{ margin: 0, fontSize: '18px', fontWeight: 700 }}>
                Admin Override ({overrideTarget.komp.nama_komponen})
              </h2>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => setOverrideTarget(null)}>
                <X size={16} />
              </button>
            </div>
            {overrideErr && (
              <div role="alert" style={{ padding: '8px 10px', marginBottom: '10px', borderRadius: '8px', backgroundColor: '#FEF2F2', color: '#991B1B', fontSize: '13px' }}>
                {overrideErr}
              </div>
            )}
            <form onSubmit={handleSubmitOverride} style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>Jenis Nilai</label>
                <select className="select" value={overrideTipe} onChange={(e) => setOverrideTipe(e.target.value as 'awal' | 'remedial')}>
                  <option value="awal">Nilai Awal</option>
                  <option value="remedial">Nilai Remedial</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>Nilai Baru (0–100) *</label>
                <input
                  type="number"
                  step="0.01"
                  min={0}
                  max={100}
                  className="input tabular-nums"
                  value={overrideScore}
                  onChange={(e) => setOverrideScore(e.target.value)}
                  required
                />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '13px', fontWeight: 600, marginBottom: '4px' }}>Alasan Tertulis (Wajib) *</label>
                <textarea
                  className="input"
                  rows={3}
                  placeholder="Jelaskan alasan perubahan nilai yang sudah dikunci..."
                  value={overrideAlasan}
                  onChange={(e) => setOverrideAlasan(e.target.value)}
                  required
                />
              </div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '8px' }}>
                <button type="button" className="btn btn-secondary" onClick={() => setOverrideTarget(null)}>Batal</button>
                <button type="submit" className="btn btn-primary" disabled={upsertMutation.isPending}>
                  Simpan Override
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {auditKrsId && (
        <div className="modal-backdrop" role="dialog" aria-modal="true">
          <div className="modal-panel" style={{ maxWidth: '760px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '16px' }}>
              <h2 style={{ margin: 0, fontSize: '18px', fontWeight: 700 }}>Riwayat Audit Log Nilai (Read-Only)</h2>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => setAuditKrsId(null)}>
                <X size={16} />
              </button>
            </div>
            {auditLogsQuery.isLoading && <LoadingState message="Memuat audit log..." rows={3} />}
            {auditLogsQuery.isError && (
              <ErrorState
                message="Gagal memuat riwayat audit log."
                onRetry={() => {
                  void auditLogsQuery.refetch();
                }}
              />
            )}
            {!auditLogsQuery.isLoading && !auditLogsQuery.isError && auditLogsQuery.data?.length === 0 && (
              <EmptyState title="Belum Ada Perubahan Nilai" description="Belum ada catatan perubahan nilai pada KRS blok ini." />
            )}
            {!auditLogsQuery.isLoading && !auditLogsQuery.isError && (auditLogsQuery.data?.length ?? 0) > 0 && (
              <div className="table-wrapper">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Waktu</th>
                      <th>Komponen</th>
                      <th>Jenis</th>
                      <th>Nilai Lama → Baru</th>
                      <th>Diubah Oleh</th>
                      <th>Alasan</th>
                    </tr>
                  </thead>
                  <tbody>
                    {auditLogsQuery.data?.map((log) => (
                      <tr key={log.id}>
                        <td className="tabular-nums" style={{ fontSize: '12px', whiteSpace: 'nowrap' }}>
                          {new Date(log.created_at).toLocaleString('id-ID')}
                        </td>
                        <td style={{ fontWeight: 600 }}>{log.nama_komponen}</td>
                        <td>
                          <span style={{ fontSize: '12px', fontWeight: 600 }}>{log.jenis_perubahan}</span>
                        </td>
                        <td className="tabular-nums">
                          {log.nilai_lama !== undefined && log.nilai_lama !== null ? log.nilai_lama.toFixed(2) : '-'} →{' '}
                          <strong>{log.nilai_baru.toFixed(2)}</strong>
                        </td>
                        <td style={{ fontSize: '12px' }}>{log.diubah_oleh_email}</td>
                        <td style={{ fontSize: '12px', color: 'var(--color-text-secondary)' }}>{log.alasan ?? '-'}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      )}
    </Layout>
  );
}
