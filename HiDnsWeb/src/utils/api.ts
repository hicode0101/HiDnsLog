import axios from 'axios';
import type {AxiosError, AxiosResponse} from "axios";
import axiosInstance from './axiosInstance.ts';

import {ref} from "vue";
import type {MenuMixedOption} from "naive-ui/es/menu/src/interface";

export interface MenuItem {
    label: string;
    key: string;
    children?: MenuItem[];
}


export function getMenus(): MenuMixedOption[] {

    let isSuper = localStorage.getItem('isSuper') === 'true'

    // 菜单配置
    const menuItems: MenuMixedOption[] = [
        {
            label: 'DNS日志',
            key: 'dns-log'
        },
        {
            label: '域名解析',
            key: 'domain-list'
        },
        {
            label: '快捷功能',
            key: 'quick-opr'
        }


    ];

    if (isSuper) {
        menuItems.push({
            label: '管理员功能',
            key: 'manager',
            children: [
                {
                    label: '系统用户',
                    key: 'sys-user'
                },
                {
                    label: '系统日志',
                    key: 'sys-log'
                },
                {
                    label: 'logs日志',
                    key: 'logs-viewer'
                }
            ]
        });
    }



    menuItems.push({
            label: '其它功能',
            key: 'others',
            children: [
                {
                    label: '修改密码',
                    key: 'change-pw'
                },
                {
                    label: '服务器信息',
                    key: 'server-info'
                }
            ]
        },
        {
            label: '心灵鸡汤',
            key: 'jitang',
            children: [
                {
                    label: '鸡汤1',
                    key: 'jitang-1'
                },
                {
                    label: '鸡汤2',
                    key: 'jitang-2'
                },
                {
                    label: '鸡汤3',
                    key: 'jitang-3'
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
        });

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
//         const response = await axiosInstance.post('/m/api/FindDnsLogs');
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
            localStorage.setItem('isSuper', response.data.isSuper);
        }

        return response.data;
    } catch (error) {
        console.error('请求出错:', error);
        if (axios.isAxiosError(error)){
            return {"code":-1, "msg": error.message};
        }else{

            return {"code":-1, "msg":"auth req error"};
        }
    }
    
}

export async function logOut(): Promise<boolean> {
    try {
        const token = localStorage.getItem('jwtToken') || '';
        const params: { [key: string]: any } = { token };
        const response = await axiosInstance.post('/m/api/Logout', params);

        if (response.data.code === 0) {
            localStorage.setItem('jwtToken', "");
            localStorage.setItem('isSuper', "");
            return true;
        }

        return false;
    } catch (error) {
        console.error('请求出错:', error);
    }
    return false;
}



export async function fetchSysUserList(
    page: number,
    pageSize: number,
    keyWord?: string
): Promise<any> {
    try {
        const params: { [key: string]: any } = { page, pageSize };
        if (keyWord) {
            params.keyWord = keyWord;
        }

        const response: AxiosResponse = await axiosInstance.post('/m/api/FindSysUserList', params);
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}

export async function fetchSysLogList(
    page: number,
    pageSize: number,
    keyWord?: string
): Promise<any> {
    try {
        const params: { [key: string]: any } = { page, pageSize };
        if (keyWord) {
            params.keyWord = keyWord;
        }

        const response: AxiosResponse = await axiosInstance.post('/m/api/FindSysLogList', params);
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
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
        const response: AxiosResponse = await axiosInstance.post('/m/api/FindDnsLogs', params);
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
    DnsType?: number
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
        const response: AxiosResponse = await axiosInstance.post('/m/api/FindDomainList', params);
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

        const response: AxiosResponse = await axiosInstance.post('/m/api/DeleteDomain', {SubDomainName:SubDomainName});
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

        const response: AxiosResponse = await axiosInstance.post('/m/api/UpdateDomain', domainData);
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}


export async function doClearDnsLogs(
    DomainNameKeyWord: string
): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/m/api/DelDnsLog', {DomainNameKeyWord:DomainNameKeyWord});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}

export async function doClearAllDnsLog(): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/m/api/ClearAllDnsLog', {Rnd: Math.random()});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}

export async function doLoadVersionInfo(): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/m/api/LoadVersionInfo', {Rnd: Math.random()});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}


export async function doLoadServerInfo(): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/m/api/LoadServerInfo', {Rnd: Math.random()});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}

export async function doLoadOthersData(): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/m/api/LoadOthersData', {Rnd: Math.random()});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}

export async function doLoadOtherDnsData(): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/m/api/LoadOtherDnsData', {Rnd: Math.random()});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error fetching data:', error);
        return {code:-1, msg:"error"};
    }
}

export async function doChangeDnsForward(
    NeedDnsForward: boolean
): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/m/api/ChangeDnsForward', {NeedDnsForward:NeedDnsForward});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error:', error);
        return {code:-1, msg:"error"};
    }
}

export async function doChangeDebugLog(
    ConsoleDebugLog: boolean
): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/m/api/ChangeDebugLog', {ConsoleDebugLog:ConsoleDebugLog});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error:', error);
        return {code:-1, msg:"error"};
    }
}

export async function doChangePwd(
    CurrPassword: string,
    NewPassword: string
): Promise<any> {
    try {

        const response: AxiosResponse = await axiosInstance.post('/m/api/ChangePwd', {CurrPassword:CurrPassword,NewPassword:NewPassword});
        //console.log(response);
        return response.data;
    } catch (error) {
        console.error('Error:', error);
        return {code:-1, msg:"error"};
    }
}