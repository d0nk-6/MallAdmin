import request from '../utils/request';

export const getRoleList = () => request.get('/roles');
export const createRole = (data: object) => request.post('/roles', data);
export const updateRole = (id: number, data: object) => request.put(`/roles/${id}`, data);
export const deleteRole = (id: number) => request.delete(`/roles/${id}`);
