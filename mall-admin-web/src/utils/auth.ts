const ACCESS_KEY = 'mall_access_token';
const REFRESH_KEY = 'mall_refresh_token';
const USER_KEY = 'mall_user';

export const getToken = () => localStorage.getItem(ACCESS_KEY);
export const setToken = (token: string) => localStorage.setItem(ACCESS_KEY, token);
export const getRefreshToken = () => localStorage.getItem(REFRESH_KEY);
export const setRefreshToken = (token: string) => localStorage.setItem(REFRESH_KEY, token);

export const getUser = () => {
  const raw = localStorage.getItem(USER_KEY);
  return raw ? JSON.parse(raw) : null;
};
export const setUser = (user: object) => localStorage.setItem(USER_KEY, JSON.stringify(user));

export const clearToken = () => {
  localStorage.removeItem(ACCESS_KEY);
  localStorage.removeItem(REFRESH_KEY);
  localStorage.removeItem(USER_KEY);
};
