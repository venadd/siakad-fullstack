import { apiFetch } from './client';
import type {
  DepartemenKlinik,
  GenerateKoasPayload,
  GenerateKoasResponse,
  JadwalRotasiKoasDetail,
  KoasMasterResponse,
  PeriodeRotasi,
  RumahSakit,
} from '../types/domain';

export const koasApi = {
  getMaster: () => apiFetch<KoasMasterResponse>('/koas/master'),
  listJadwal: (params: { angkatan?: number; rumah_sakit_id?: string; periode_id?: string }) => {
    const sp = new URLSearchParams();
    if (params.angkatan) sp.set('angkatan', String(params.angkatan));
    if (params.rumah_sakit_id) sp.set('rumah_sakit_id', params.rumah_sakit_id);
    if (params.periode_id) sp.set('periode_id', params.periode_id);
    const qs = sp.toString();
    return apiFetch<JadwalRotasiKoasDetail[]>(`/koas/jadwal${qs ? `?${qs}` : ''}`);
  },
  generateJadwal: (payload: GenerateKoasPayload) =>
    apiFetch<GenerateKoasResponse>('/koas/jadwal/generate', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  upsertKapasitas: (payload: {
    departemen_id: string;
    rumah_sakit_id: string;
    periode_id: string;
    kuota: number;
  }) =>
    apiFetch('/koas/kapasitas', {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  createRumahSakit: (payload: { kode: string; nama: string; kota: string }) =>
    apiFetch<RumahSakit>('/koas/rumah-sakit', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  createDepartemen: (payload: {
    kode: string;
    nama: string;
    durasi_minggu: number;
    wajib: boolean;
  }) =>
    apiFetch<DepartemenKlinik>('/koas/departemen', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  createPeriode: (payload: {
    nama_periode: string;
    tanggal_mulai: string;
    tanggal_selesai: string;
  }) =>
    apiFetch<PeriodeRotasi>('/koas/periode', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
};
