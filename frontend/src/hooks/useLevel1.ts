import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  blokApi,
  dosenApi,
  mahasiswaApi,
  tahunAkademikApi,
  type BlokQueryParams,
  type MahasiswaQueryParams,
} from '../api/level1';
import type {
  UpsertBlokPayload,
  UpsertDosenPayload,
  UpsertMahasiswaPayload,
} from '../types/domain';

export function useMahasiswaList(params: MahasiswaQueryParams) {
  return useQuery({
    queryKey: ['mahasiswa', params],
    queryFn: () => mahasiswaApi.list(params),
  });
}

export function useCreateMahasiswa() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: UpsertMahasiswaPayload) => mahasiswaApi.create(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['mahasiswa'] });
    },
  });
}

export function useUpdateMahasiswa() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UpsertMahasiswaPayload }) =>
      mahasiswaApi.update(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['mahasiswa'] });
    },
  });
}

export function useDeleteMahasiswa() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => mahasiswaApi.remove(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['mahasiswa'] });
    },
  });
}

export function useBlokList(params: BlokQueryParams) {
  return useQuery({
    queryKey: ['blok', params],
    queryFn: () => blokApi.list(params),
  });
}

export function useCreateBlok() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: UpsertBlokPayload) => blokApi.create(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['blok'] });
    },
  });
}

export function useUpdateBlok() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UpsertBlokPayload }) =>
      blokApi.update(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['blok'] });
    },
  });
}

export function useDeleteBlok() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => blokApi.remove(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['blok'] });
    },
  });
}

export function useDosenList(params: { page?: number; limit?: number; search?: string }) {
  return useQuery({
    queryKey: ['dosen', params],
    queryFn: () => dosenApi.list(params),
  });
}

export function useCreateDosen() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: UpsertDosenPayload) => dosenApi.create(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['dosen'] });
    },
  });
}

export function useUpdateDosen() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UpsertDosenPayload }) =>
      dosenApi.update(id, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['dosen'] });
    },
  });
}

export function useDeleteDosen() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => dosenApi.remove(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['dosen'] });
    },
  });
}

export function useTahunAkademikList(params: { page?: number; limit?: number; is_aktif?: boolean }) {
  return useQuery({
    queryKey: ['tahun-akademik', params],
    queryFn: () => tahunAkademikApi.list(params),
  });
}
