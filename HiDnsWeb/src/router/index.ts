import { createRouter, createWebHistory } from 'vue-router';
import Login from '../components/Login.vue';
import Main from '../components/Main.vue';
import SysLogs from '../components/SysLogs.vue';
import SysUsers from '../components/SysUsers.vue';
import DnsLogs from '../components/DnsLogs.vue';
import DomainList from '../components/DomainList.vue';
import QuickOpr from '../components/QuickOpr.vue';
import Configs from '../components/Configs.vue';
import ChangePW from '../components/ChangePW.vue';
import ServerInfo from '../components/ServerInfo.vue';
import About from '../components/About.vue';

import LogsViewer from '../components/LogsViewer.vue';

const basePath = import.meta.env.VITE_APP_BASE_PATH;
const routes = [
    {
        path: basePath+'/login',
        component: Login
    },
    {
        path: basePath+'/main',
        component: Main
    },
    {
        path: basePath+'/SysUsers',
        component: SysUsers
    },
    {
        path: basePath+'/SysLogs',
        component: SysLogs
    },
    {
        path: basePath+'/DnsLogs',
        component: DnsLogs
    },
    {
        path: basePath+'/DomainList',
        component: DomainList
    },
    {
        path: basePath+'/Configs',
        component: Configs
    },
    {
        path: basePath+'/ServerInfo',
        component: ServerInfo
    },
    {
        path: basePath+'/ChangePw',
        component: ChangePW
    },
    {
        path: basePath+'/About',
        component: About
    },
    {
        path: basePath+'/QuickOpr',
        component: QuickOpr
    },
    {
        path: basePath+'/LogsViewer',
        component: LogsViewer
    },
    {
        path: '/:pathMatch(.*)*',
        component: Login
    }
    
];

const router = createRouter({
    history: createWebHistory(),
    routes
});

/**
 * 路由守卫
 */
router.beforeEach(async (to) => {
    console.log('beforeEach...',to.path);

    if (to.path.endsWith("/login")){
        return true;
    }

    const jwtToken = localStorage.getItem('jwtToken');
    if (jwtToken && jwtToken.length > 0) {
        console.log('jwtToken 是有效值');
        return true;
    } else {
        console.log('jwtToken 无效或不存在');
        //router.push('/login');
        router.push({ path: basePath+'/login', replace: true });
    }

});


router.afterEach((to) => {

    console.log('afterEach...');

});


export default router;