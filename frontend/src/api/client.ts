import type { APIResponse, AuthTokenPair } from '../types/domain';
import {
  clearTokens,
  getAccessToken,
  getRefreshToken,
  notifySessionExpired,
  setAccessToken,
  setRefreshToken,
} from './authStorage';

export const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080/api/v1';

export class ApiError extends Error {
  readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

let activeRefreshPromise: Promise<AuthTokenPair | null> | null = null;

export async function refreshSessionTokens(): Promise<AuthTokenPair | null> {
  if (activeRefreshPromise) {
    return activeRefreshPromise;
  }

  const refreshToken = getRefreshToken();
  if (!refreshToken) {
    return null;
  }

  activeRefreshPromise = (async () => {
    try {
      const response = await fetch(`${API_BASE_URL}/auth/refresh`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ refresh_token: refreshToken }),
      });

      const body = (await response.json()) as APIResponse<AuthTokenPair>;
      if (!response.ok || !body.success || !body.data) {
        clearTokens();
        return null;
      }

      setAccessToken(body.data.access_token);
      setRefreshToken(body.data.refresh_token);
      return body.data;
    } catch {
      return null;
    } finally {
      activeRefreshPromise = null;
    }
  })();

  return activeRefreshPromise;
}

export async function apiFetch<T>(
  path: string,
  options?: RequestInit,
  skipAuthRetry = false
): Promise<T> {
  const token = getAccessToken();
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...((options?.headers as Record<string, string> | undefined) ?? {}),
  };

  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    headers,
  });

  if (response.status === 401 && !skipAuthRetry && path !== '/auth/login' && path !== '/auth/refresh') {
    const refreshed = await refreshSessionTokens();
    if (refreshed) {
      return apiFetch<T>(path, options, true);
    }
    notifySessionExpired();
  }

  const body = (await response.json()) as APIResponse<T>;
  if (!response.ok || !body.success || body.data === undefined) {
    throw new ApiError(
      body.error ?? `Permintaan gagal (${response.status})`,
      response.status
    );
  }

  return body.data;
}
