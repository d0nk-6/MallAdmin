import request from '../utils/request';

export const login = (data: { username: string; password: string }) =>
  request.post('/auth/login', data);

export const refreshToken = (data: { refresh_token: string }) =>
  request.post('/auth/refresh', data);

export const getMe = () => request.get('/auth/me');
