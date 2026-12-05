import { apiFetch } from './client';
import type {
  AssignBlokDosenPayload,
  BlokDosenAssignment,
  KrsBlokDetail,
  KrsOverview,
  RegisterKrsPayload,
} from '../types/domain';

function buildQuery(params: Record<string, string | number | undefined>): string {
  const searchParams = new URLSearchParams();
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== '') {
      searchParams.set(k, String(v));
    }
  });
  const qs = searchParams.toString();
  return qs ? `?${qs}` : '';
}

export const blokDosenApi = {
  list: (params: { dosen_id?: string; tahun_akademik_id?: string }) =>
    apiFetch<BlokDosenAssignment[]>(`/blok-dosen${buildQuery(params)}`),
  assign: (blokId: string, payload: AssignBlokDosenPayload) =>
    apiFetch<{ message: string }>(`/blok/${blokId}/dosen`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
};

export const krsApi = {
  overview: (params: {
    mahasiswa_id?: string;
    tahun_akademik_id?: string;
    semester_ambil?: number;
  }) => apiFetch<KrsOverview>(`/krs/overview${buildQuery(params)}`),
  list: (params: {
    mahasiswa_id?: string;
    tahun_akademik_id?: string;
    semester_ambil?: number;
  }) => apiFetch<KrsBlokDetail[]>(`/krs${buildQuery(params)}`),
  register: (payload: RegisterKrsPayload) =>
    apiFetch<KrsBlokDetail>('/krs', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
};
