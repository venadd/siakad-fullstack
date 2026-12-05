import { apiFetch } from './client';
import type {
  Blok,
  Dosen,
  Mahasiswa,
  PaginatedResult,
  TahunAkademik,
  UpsertBlokPayload,
  UpsertDosenPayload,
  UpsertMahasiswaPayload,
} from '../types/domain';

function buildQuery(params: Record<string, string | number | boolean | undefined>): string {
  const searchParams = new URLSearchParams();
  Object.entries(params).forEach(([key, val]) => {
    if (val !== undefined && val !== '') {
      searchParams.set(key, String(val));
    }
  });
  const qs = searchParams.toString();
  return qs ? `?${qs}` : '';
}

export interface MahasiswaQueryParams {
  page?: number;
  limit?: number;
  search?: string;
  status?: string;
  angkatan?: number;
}

export const mahasiswaApi = {
  list: (params: MahasiswaQueryParams) =>
    apiFetch<PaginatedResult<Mahasiswa>>(`/mahasiswa${buildQuery({ ...params })}`),
  create: (payload: UpsertMahasiswaPayload) =>
    apiFetch<Mahasiswa>('/mahasiswa', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  update: (id: string, payload: UpsertMahasiswaPayload) =>
    apiFetch<Mahasiswa>(`/mahasiswa/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  remove: (id: string) =>
    apiFetch<{ message: string }>(`/mahasiswa/${id}`, {
      method: 'DELETE',
    }),
};

export interface BlokQueryParams {
  page?: number;
  limit?: number;
  search?: string;
  semester?: number;
}

export const blokApi = {
  list: (params: BlokQueryParams) =>
    apiFetch<PaginatedResult<Blok>>(`/blok${buildQuery({ ...params })}`),
  create: (payload: UpsertBlokPayload) =>
    apiFetch<Blok>('/blok', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  update: (id: string, payload: UpsertBlokPayload) =>
    apiFetch<Blok>(`/blok/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  remove: (id: string) =>
    apiFetch<{ message: string }>(`/blok/${id}`, {
      method: 'DELETE',
    }),
};

export const dosenApi = {
  list: (params: { page?: number; limit?: number; search?: string }) =>
    apiFetch<PaginatedResult<Dosen>>(`/dosen${buildQuery({ ...params })}`),
  create: (payload: UpsertDosenPayload) =>
    apiFetch<Dosen>('/dosen', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  update: (id: string, payload: UpsertDosenPayload) =>
    apiFetch<Dosen>(`/dosen/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  remove: (id: string) =>
    apiFetch<{ message: string }>(`/dosen/${id}`, {
      method: 'DELETE',
    }),
};

export const tahunAkademikApi = {
  list: (params: { page?: number; limit?: number; is_aktif?: boolean }) =>
    apiFetch<PaginatedResult<TahunAkademik>>(`/tahun-akademik${buildQuery({ ...params })}`),
};
