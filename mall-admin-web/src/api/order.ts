import request from '../utils/request';

export const getOrderList = (params: object) => request.get('/orders', { params });
export const getOrderDetail = (id: number) => request.get(`/orders/${id}`);
export const updateOrderStatus = (id: number, status: string) =>
  request.put(`/orders/${id}/status`, { status });
