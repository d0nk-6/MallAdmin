import request from '../utils/request';

export const getProductList = (params: object) => request.get('/products', { params });
export const createProduct = (data: object) => request.post('/products', data);
export const updateProduct = (id: number, data: object) => request.put(`/products/${id}`, data);
export const deleteProduct = (id: number) => request.delete(`/products/${id}`);
export const updateProductStatus = (id: number, status: number) =>
  request.patch(`/products/${id}/status`, { status });

export const getCategories = () => request.get('/categories');
export const createCategory = (data: object) => request.post('/categories', data);
export const updateCategory = (id: number, data: object) => request.put(`/categories/${id}`, data);
export const deleteCategory = (id: number) => request.delete(`/categories/${id}`);
