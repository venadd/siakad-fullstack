import { apiFetch } from './client';
import type { AuthTokenPair, AuthUserProfile, LoginPayload } from '../types/domain';

export const authApi = {
  login: (payload: LoginPayload) =>
    apiFetch<AuthTokenPair>('/auth/login', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  logout: (refreshToken: string) =>
    apiFetch<{ message: string }>('/auth/logout', {
      method: 'POST',
      body: JSON.stringify({ refresh_token: refreshToken }),
    }),
  me: () => apiFetch<AuthUserProfile>('/auth/me'),
};
