import { create } from 'zustand';
import { getToken, setToken, setRefreshToken, setUser, getUser, clearToken } from '../utils/auth';

interface AuthState {
  token: string | null;
  user: { username: string; role_id: number } | null;
  login: (access: string, refresh: string, user: object) => void;
  logout: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  token: getToken(),
  user: getUser(),
  login: (access, refresh, user) => {
    setToken(access);
    setRefreshToken(refresh);
    setUser(user);
    set({ token: access, user: user as AuthState['user'] });
  },
  logout: () => {
    clearToken();
    set({ token: null, user: null });
  },
}));
