import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { nilaiApi, transkripApi } from '../api/level3';
import type { InputNilaiPayload } from '../types/domain';

export function usePesertaBlok(blokId: string, tahunAkademikId: string) {
  return useQuery({
    queryKey: ['peserta-blok', blokId, tahunAkademikId],
    queryFn: () => nilaiApi.getPeserta(blokId, tahunAkademikId),
    enabled: Boolean(blokId && tahunAkademikId),
  });
}

export function useUpsertNilai() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      krsBlokId,
      payload,
      mode,
    }: {
      krsBlokId: string;
      payload: InputNilaiPayload;
      mode: 'normal' | 'remedial' | 'override';
    }) => {
      if (mode === 'override') {
        return nilaiApi.adminOverride(krsBlokId, payload);
      }
      if (mode === 'remedial') {
        return nilaiApi.inputRemedial(krsBlokId, payload);
      }
      return nilaiApi.upsertNilai(krsBlokId, payload);
    },
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['peserta-blok'] });
      void qc.invalidateQueries({ queryKey: ['audit-logs'] });
      void qc.invalidateQueries({ queryKey: ['transkrip'] });
    },
  });
}

export function useLockNilai() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ krsBlokId, version }: { krsBlokId: string; version: number }) =>
      nilaiApi.lockNilai(krsBlokId, version),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['peserta-blok'] });
    },
  });
}

export function useAuditLogs(krsBlokId: string | null) {
  return useQuery({
    queryKey: ['audit-logs', krsBlokId],
    queryFn: () => nilaiApi.listAuditLogs(krsBlokId ?? ''),
    enabled: Boolean(krsBlokId),
  });
}

export function useTranskrip(mahasiswaId: string | undefined) {
  return useQuery({
    queryKey: ['transkrip', mahasiswaId],
    queryFn: () => transkripApi.get(mahasiswaId ?? ''),
    enabled: Boolean(mahasiswaId),
  });
}
