import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { blokDosenApi, krsApi } from '../api/level2';
import type { AssignBlokDosenPayload, RegisterKrsPayload } from '../types/domain';

export function useBlokDosenList(params: { dosen_id?: string; tahun_akademik_id?: string }) {
  return useQuery({
    queryKey: ['blok-dosen', params],
    queryFn: () => blokDosenApi.list(params),
  });
}

export function useAssignBlokDosen() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ blokId, payload }: { blokId: string; payload: AssignBlokDosenPayload }) =>
      blokDosenApi.assign(blokId, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['blok-dosen'] });
    },
  });
}

export function useKrsOverview(
  params: {
    mahasiswa_id?: string;
    tahun_akademik_id?: string;
    semester_ambil?: number;
  },
  enabled = true
) {
  return useQuery({
    queryKey: ['krs-overview', params],
    queryFn: () => krsApi.overview(params),
    enabled,
  });
}

export function useRegisterKrs() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: RegisterKrsPayload) => krsApi.register(payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['krs-overview'] });
      void qc.invalidateQueries({ queryKey: ['krs'] });
    },
  });
}
