import { createContext, useContext, useMemo, useState } from 'react';
import { api } from '../api/client';
import type { AuthResponse, Role, User } from '../types/api';

interface AuthState {
  token: string | null;
  role: Role | null;
  user: User | null;
}

interface AuthContextValue extends AuthState {
  loginAs(role: Role): Promise<void>;
  login(email: string, password: string): Promise<void>;
  register(email: string, password: string): Promise<void>;
  logout(): void;
}

const STORAGE_KEY = 'assistantCatalogAuth';
const AuthContext = createContext<AuthContextValue | undefined>(undefined);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [state, setState] = useState<AuthState>(() => readAuth());

  const value = useMemo<AuthContextValue>(
    () => ({
      ...state,
      async loginAs(role) {
        saveAuth(setState, await api.dummyLogin(role));
      },
      async login(email, password) {
        saveAuth(setState, await api.login(email, password));
      },
      async register(email, password) {
        saveAuth(setState, await api.register(email, password));
      },
      logout() {
        localStorage.removeItem(STORAGE_KEY);
        setState({ token: null, role: null, user: null });
      }
    }),
    [state]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const value = useContext(AuthContext);
  if (!value) {
    throw new Error('useAuth must be used inside AuthProvider');
  }
  return value;
}

function saveAuth(setState: (state: AuthState) => void, response: AuthResponse) {
  const next = { token: response.token, role: response.role, user: response.user };
  localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  setState(next);
}

function readAuth(): AuthState {
  const raw = localStorage.getItem(STORAGE_KEY);
  if (!raw) {
    return { token: null, role: null, user: null };
  }
  try {
    return JSON.parse(raw) as AuthState;
  } catch {
    localStorage.removeItem(STORAGE_KEY);
    return { token: null, role: null, user: null };
  }
}
