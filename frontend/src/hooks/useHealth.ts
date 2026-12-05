import { useQuery } from '@tanstack/react-query';
import { apiFetch } from '../api/client';
import type { HealthStatus } from '../types/domain';

export function useHealth() {
  return useQuery({
    queryKey: ['health'],
    queryFn: () => apiFetch<HealthStatus>('/health'),
    retry: 1,
  });
}
