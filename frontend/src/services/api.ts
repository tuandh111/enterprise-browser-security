import axios from 'axios';

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('access_token');
      localStorage.removeItem('refresh_token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export const authAPI = {
  login: (username: string, password: string) =>
    api.post('/auth/login', { username, password }),
  refresh: (refreshToken: string) =>
    api.post('/auth/refresh', { refresh_token: refreshToken }),
  logout: () => api.post('/auth/logout'),
};

export const deviceAPI = {
  list: (page = 1, limit = 20) =>
    api.get(`/devices?page=${page}&limit=${limit}`),
  get: (id: string) => api.get(`/devices/${id}`),
  create: (data: any) => api.post('/devices', data),
  update: (id: string, data: any) => api.put(`/devices/${id}`, data),
  delete: (id: string) => api.delete(`/devices/${id}`),
  sync: (id: string) => api.post(`/devices/${id}/sync`),
};

export const policyAPI = {
  list: () => api.get('/policies'),
  get: (id: string) => api.get(`/policies/${id}`),
  create: (data: any) => api.post('/policies', data),
  update: (id: string, data: any) => api.put(`/policies/${id}`, data),
  delete: (id: string) => api.delete(`/policies/${id}`),
  activate: (id: string) => api.post(`/policies/${id}/activate`),
  deactivate: (id: string) => api.post(`/policies/${id}/deactivate`),
};

export const userAPI = {
  list: () => api.get('/users'),
  get: (id: string) => api.get(`/users/${id}`),
  create: (data: any) => api.post('/users', data),
  update: (id: string, data: any) => api.put(`/users/${id}`, data),
  delete: (id: string) => api.delete(`/users/${id}`),
};

export const auditAPI = {
  list: (page = 1, limit = 20) =>
    api.get(`/audit-logs?page=${page}&limit=${limit}`),
  stats: (days = 7) => api.get(`/audit-logs/stats?days=${days}`),
  export: (format = 'csv') => api.get(`/audit-logs/export?format=${format}`),
};

export const reportAPI = {
  dashboard: () => api.get('/reports/dashboard'),
  devices: () => api.get('/reports/devices'),
  security: () => api.get('/reports/security'),
};

export default api;
