import request from '../utils/request';

export const getUserList = (params: { page: number; size: number; keyword?: string }) =>
  request.get('/users', { params });

export const createUser = (data: object) => request.post('/users', data);
export const updateUser = (id: number, data: object) => request.put(`/users/${id}`, data);
export const updateUserStatus = (id: number, status: number) =>
  request.patch(`/users/${id}/status`, { status });
