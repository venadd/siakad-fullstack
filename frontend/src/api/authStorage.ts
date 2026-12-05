const REFRESH_TOKEN_KEY = 'siakad_refresh_token';

// Access token lives strictly in memory to reduce XSS exposure.
let inMemoryAccessToken: string | null = null;
let onSessionExpiredCallback: (() => void) | null = null;

export function getAccessToken(): string | null {
  return inMemoryAccessToken;
}

export function setAccessToken(token: string | null): void {
  inMemoryAccessToken = token;
}

export function getRefreshToken(): string | null {
  return sessionStorage.getItem(REFRESH_TOKEN_KEY);
}

export function setRefreshToken(token: string | null): void {
  if (token) {
    sessionStorage.setItem(REFRESH_TOKEN_KEY, token);
  } else {
    sessionStorage.removeItem(REFRESH_TOKEN_KEY);
  }
}

export function clearTokens(): void {
  inMemoryAccessToken = null;
  sessionStorage.removeItem(REFRESH_TOKEN_KEY);
}

export function setOnSessionExpired(cb: () => void): void {
  onSessionExpiredCallback = cb;
}

export function notifySessionExpired(): void {
  clearTokens();
  onSessionExpiredCallback?.();
}
