import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { authApi } from '../api/auth';
import {
  clearTokens,
  getRefreshToken,
  setAccessToken,
  setOnSessionExpired,
  setRefreshToken,
} from '../api/authStorage';
import { refreshSessionTokens } from '../api/client';
import type { AuthUserProfile, LoginPayload } from '../types/domain';

interface AuthContextValue {
  user: AuthUserProfile | null;
  isLoading: boolean;
  login: (payload: LoginPayload) => Promise<AuthUserProfile>;
  logout: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthUserProfile | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const queryClient = useQueryClient();

  useEffect(() => {
    setOnSessionExpired(() => {
      setUser(null);
      queryClient.clear();
    });

    const restore = async () => {
      try {
        if (!getRefreshToken()) {
          setIsLoading(false);
          return;
        }
        const pair = await refreshSessionTokens();
        if (pair) {
          setUser(pair.user);
        } else {
          clearTokens();
          setUser(null);
        }
      } finally {
        setIsLoading(false);
      }
    };

    void restore();
  }, [queryClient]);

  const login = useCallback(
    async (payload: LoginPayload): Promise<AuthUserProfile> => {
      const pair = await authApi.login(payload);
      setAccessToken(pair.access_token);
      setRefreshToken(pair.refresh_token);
      setUser(pair.user);
      queryClient.clear();
      return pair.user;
    },
    [queryClient]
  );

  const logout = useCallback(async () => {
    const refreshToken = getRefreshToken();
    try {
      if (refreshToken) {
        await authApi.logout(refreshToken);
      }
    } catch {
      // Ignore network errors during logout cleanup
    } finally {
      clearTokens();
      setUser(null);
      queryClient.clear();
    }
  }, [queryClient]);

  return (
    <AuthContext.Provider value={{ user, isLoading, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth harus digunakan di dalam AuthProvider');
  }
  return ctx;
}
