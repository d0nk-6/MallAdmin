import request from '../utils/request';

export const getStats = () => request.get('/dashboard/stats');
export const getTrends = (days = 7) => request.get('/dashboard/trends', { params: { days } });
