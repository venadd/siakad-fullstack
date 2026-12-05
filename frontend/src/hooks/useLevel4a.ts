import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { koasApi } from '../api/level4a';
import type { GenerateKoasPayload } from '../types/domain';

export function useKoasMaster() {
  return useQuery({
    queryKey: ['koas-master'],
    queryFn: () => koasApi.getMaster(),
  });
}

export function useKoasJadwal(params: {
  angkatan?: number;
  rumah_sakit_id?: string;
  periode_id?: string;
}) {
  return useQuery({
    queryKey: ['koas-jadwal', params],
    queryFn: () => koasApi.listJadwal(params),
  });
}

export function useGenerateKoas() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: GenerateKoasPayload) => koasApi.generateJadwal(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['koas-jadwal'] });
    },
  });
}

export function useUpsertKapasitas() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      departemen_id: string;
      rumah_sakit_id: string;
      periode_id: string;
      kuota: number;
    }) => koasApi.upsertKapasitas(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['koas-master'] });
    },
  });
}

export function useCreateRumahSakit() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: { kode: string; nama: string; kota: string }) =>
      koasApi.createRumahSakit(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['koas-master'] });
    },
  });
}

export function useCreateDepartemen() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      kode: string;
      nama: string;
      durasi_minggu: number;
      wajib: boolean;
    }) => koasApi.createDepartemen(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['koas-master'] });
    },
  });
}

export function useCreatePeriode() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: {
      nama_periode: string;
      tanggal_mulai: string;
      tanggal_selesai: string;
    }) => koasApi.createPeriode(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['koas-master'] });
    },
  });
}
