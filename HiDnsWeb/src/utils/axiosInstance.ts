// src/utils/axiosInstance.ts

import axios from 'axios';
import type { AxiosInstance, AxiosResponse } from 'axios';

const basePath = import.meta.env.VITE_APP_BASE_PATH;

// 获取 JWT Token，这里假设你已经将 Token 存储在本地存储中
const getToken = () => localStorage.getItem('jwtToken');

// 创建 Axios 实例
const axiosInstance: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 10000,
  //withCredentials: true,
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


// 添加响应拦截器
axiosInstance.interceptors.response.use(
    // 成功响应的回调函数
    (response) => {
        // 这里可以对响应数据进行处理，例如统一处理返回的数据结构
        // 假设后端返回的数据结构为 { code: 200, message: '成功', data: {... } }

        //console.log(response.status);
        //.log(response);
        if (response.status === 200) {
            // 业务逻辑处理成功，返回数据部分
            return response;
        } else {

            // 业务逻辑处理失败，抛出错误
            throw new Error(response.data.msg);
        }
    },
    // 错误响应的回调函数
    (error) => {
        // 这里可以对错误进行统一处理，例如根据不同的状态码进行不同的处理
        console.log('请求出错:', error);
        if (error.response) {
            // 请求已发送，服务器返回了非 2xx 的状态码
            const { status } = error.response;
            switch (status) {
                case 401:
                    localStorage.setItem('jwtToken', "");
                    // 未授权，可能需要跳转到登录页面
                    console.log('未授权，请登录');
                    window.open(basePath+'/login?r=1', '_self');
                    break;
                case 404:
                    // 请求的资源不存在
                    console.log('请求的资源不存在');
                    break;
                case 500:
                    // 服务器内部错误
                    console.log('服务器内部错误');
                    break;
                default:
                    console.log(`请求出错，状态码: `, status);
            }
        } else if (error.request) {
            // 请求已发送，但没有收到响应
            console.log('没有收到服务器的响应');
            setInterval(function (){
                localStorage.setItem('jwtToken', "");
                window.open(basePath+'/login?r=2', '_self');
            }, 3000);
            
        } else {
            // 在设置请求时发生了错误
            console.log('请求设置出错:', error.message);
        }
        // 返回一个被拒绝的 Promise，以便后续的错误处理
        return Promise.reject(error);
    }
);

export default axiosInstance;