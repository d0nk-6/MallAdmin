import axios from 'axios';
import { getToken, setToken, clearToken, getRefreshToken } from './auth';

const request = axios.create({
  baseURL: '/api',
  timeout: 10000,
});

let isRefreshing = false;
let pendingRequests: Array<(token: string) => void> = [];

const executePending = (token: string) => {
  pendingRequests.forEach((cb) => cb(token));
  pendingRequests = [];
};

request.interceptors.request.use((config) => {
  const token = getToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

request.interceptors.response.use(
  (res) => res.data,
  async (error) => {
    const { config, response } = error;
    if (response?.status === 401 && !config._retry) {
      const refreshToken = getRefreshToken();
      if (!refreshToken) {
        clearToken();
        window.location.href = '/login';
        return Promise.reject(error);
      }
      if (isRefreshing) {
        return new Promise((resolve) => {
          pendingRequests.push((token: string) => {
            config.headers.Authorization = `Bearer ${token}`;
            resolve(request(config));
          });
        });
      }
      config._retry = true;
      isRefreshing = true;
      try {
        const res = await axios.post('/api/auth/refresh', { refresh_token: refreshToken });
        const { access_token } = res.data.data;
        setToken(access_token);
        executePending(access_token);
        config.headers.Authorization = `Bearer ${access_token}`;
        return request(config);
      } catch {
        clearToken();
        window.location.href = '/login';
        return Promise.reject(error);
      } finally {
        isRefreshing = false;
      }
    }
    return Promise.reject(error);
  }
);

export default request;
