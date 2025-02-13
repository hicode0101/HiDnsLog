// src/utils/axiosInstance.ts

import axios from 'axios';
import type { AxiosInstance, AxiosResponse } from 'axios';
// 获取 JWT Token，这里假设你已经将 Token 存储在本地存储中
const getToken = () => localStorage.getItem('jwtToken');

// 创建 Axios 实例
const axiosInstance: AxiosInstance = axios.create({
  baseURL: 'http://127.0.0.1:8053',
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 10000,
});

// 请求拦截器，在请求发送前设置 JWT Token
axiosInstance.interceptors.request.use(
  (config) => {
    const token = getToken();
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

export default axiosInstance;