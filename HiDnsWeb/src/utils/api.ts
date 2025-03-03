
import axiosInstance from './axiosInstance.ts';
import type {AxiosResponse} from "axios";
import {ref} from "vue";

export interface MenuItem {
    label: string;
    key: string;
    children?: MenuItem[];
}
export function getMenus(): MenuItem[] {
    // 菜单配置
    const menuItems = [
        {
            label: 'DNS日志',
            key: 'dns-log'
        },
        {
            label: '域名解析',
            key: 'domain-list'
        },
        {
            label: '系统配置',
            key: 'configs',
            children: [
                {
                    label: '核心配置',
                    key: 'sys-config'
                },
                {
                    label: '用户配置',
                    key: 'user-config'
                }
            ]
        },
        {
            label: '关于',
            key: 'about'
        },
        {
            label: '退出系统',
            key: 'logout'
        }
    ];

    return menuItems;
}

// axiosInstance.post('/authLogin').then(response => {
//   console.log(response.data);
//   console.log(response.data.token);
//   localStorage.setItem('jwtToken', response.data.token);
// });


// const authLogin = async () => {
//     try {
//         const response = await axiosInstance.post('/authLogin');
//         localStorage.setItem('jwtToken', response.data.token);
//     } catch (error) {
//         console.error('请求出错:', error);
//     }
// };

// const data = ref<any>(null);
// const fetchData = async () => {
//     try {
//         const response = await axiosInstance.post('/api/FindDnsLogs');
//         data.value = response.data;
//     } catch (error) {
//         console.error('请求出错:', error);
//     }
// };

export async function authLogin(userName: string,passWord: string): Promise<any> {
    try {
        const params: { [key: string]: any } = { userName, passWord };
        const response = await axiosInstance.post('/authLogin', params);

        if (response.data.code === 0) {
            localStorage.setItem('jwtToken', response.data.token);
        }

        return response.data;
    } catch (error) {
        console.error('请求出错:', error);
    }
    return {"code":-1, "msg":"error"};
}

export async function logOut(): Promise<boolean> {
    try {
        const token = localStorage.getItem('jwtToken') || '';
        const params: { [key: string]: any } = { token };
        const response = await axiosInstance.post('/api/Logout', params);

        if (response.data.code === 0) {
            localStorage.setItem('jwtToken', "");
            return true;
        }

        return false;
    } catch (error) {
        console.error('请求出错:', error);
    }
    return false;
}

export interface DnsLogData {
    // 根据接口返回的数据结构定义类型
    // 示例字段
    id: number;
    domain: string;
    // 其他字段...
}

export async function fetchDnsLogs(
    page: number,
    pageSize: number,
    domain?: string
): Promise<any> {
    try {
        //const params = {page:page, pageSize:pageSize, domain:domain };
        const params: { [key: string]: any } = { page, pageSize };
        if (domain) {
            params.domain = domain;
        }
        const response: AxiosResponse = await axiosInstance.post('/api/FindDnsLogs', params);
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}


export async function fetchDomainList(
    page: number,
    pageSize: number,
    domain?: string,
    DnsType?: string
): Promise<any> {
    try {
        //const params = {page:page, pageSize:pageSize, domain:domain };
        const params: { [key: string]: any } = { page, pageSize };
        if (domain) {
            params.domain = domain;
        }
        if (DnsType) {
            params.DnsType = DnsType;
        }
        const response: AxiosResponse = await axiosInstance.post('/api/FindDomainList', params);
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}

export async function deleteDomain(
    SubDomainName: string
): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/api/DeleteDomain', {SubDomainName:SubDomainName});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}

export async function updateDomain(
    domainData: any
): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/api/UpdateDomain', domainData);
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}