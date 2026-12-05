import { getAccessToken, notifySessionExpired } from './authStorage';
import { API_BASE_URL, ApiError, apiFetch, refreshSessionTokens } from './client';
import type {
  AuditLogDetail,
  InputNilaiPayload,
  PesertaBlokResponse,
  TranskripResponse,
} from '../types/domain';

export const nilaiApi = {
  getPeserta: (blokId: string, tahunAkademikId: string) =>
    apiFetch<PesertaBlokResponse>(
      `/dosen/blok/${blokId}/peserta?tahun_akademik_id=${encodeURIComponent(tahunAkademikId)}`
    ),
  upsertNilai: (krsBlokId: string, payload: InputNilaiPayload) =>
    apiFetch(`/nilai/${krsBlokId}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  inputRemedial: (krsBlokId: string, payload: InputNilaiPayload) =>
    apiFetch(`/nilai/${krsBlokId}/remedial`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  adminOverride: (krsBlokId: string, payload: InputNilaiPayload) =>
    apiFetch(`/nilai/${krsBlokId}/override`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  lockNilai: (krsBlokId: string, version: number) =>
    apiFetch(`/nilai/${krsBlokId}/lock`, {
      method: 'POST',
      body: JSON.stringify({ version }),
    }),
  listAuditLogs: (krsBlokId: string) =>
    apiFetch<AuditLogDetail[]>(`/nilai/${krsBlokId}/audit-logs`),
};

export const transkripApi = {
  get: (mahasiswaId: string) =>
    apiFetch<TranskripResponse>(`/transkrip/${mahasiswaId}`),

  downloadExport: async (
    mahasiswaId: string,
    format: 'csv' | 'pdf',
    retry = false
  ): Promise<void> => {
    const token = getAccessToken();
    const res = await fetch(
      `${API_BASE_URL}/transkrip/${mahasiswaId}/export?format=${format}`,
      {
        headers: token ? { Authorization: `Bearer ${token}` } : {},
      }
    );

    if (res.status === 401 && !retry) {
      const refreshed = await refreshSessionTokens();
      if (refreshed) {
        return transkripApi.downloadExport(mahasiswaId, format, true);
      }
      notifySessionExpired();
    }

    if (!res.ok) {
      throw new ApiError(`Gagal mengekspor transkrip (${res.status})`, res.status);
    }

    const blob = await res.blob();
    const url = window.URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `transkrip_${mahasiswaId}.${format}`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.URL.revokeObjectURL(url);
  },
};
