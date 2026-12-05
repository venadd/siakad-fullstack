import type { APIResponse } from '../types/domain';

const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080/api/v1';

export class ApiError extends Error {
  readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

export async function apiFetch<T>(
  path: string,
  options?: RequestInit
): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(options?.headers ?? {}),
    },
  });

  const body = (await response.json()) as APIResponse<T>;
  if (!response.ok || !body.success || body.data === undefined) {
    throw new ApiError(
      body.error ?? `Permintaan gagal (${response.status})`,
      response.status
    );
  }

  return body.data;
}
