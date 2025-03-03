import { createRouter, createWebHistory } from 'vue-router';
import Login from '../components/Login.vue';
import Main from '../components/Main.vue';
import DnsLogs from '../components/DnsLogs.vue';
import DomainList from '../components/DomainList.vue';
import Configs from '../components/Configs.vue';
import Others from '../components/Others.vue';
import About from '../components/About.vue';

const routes = [
    {
        path: '/login',
        component: Login
    },
    {
        path: '/main',
        component: Main
    },
    {
        path: '/DnsLogs',
        component: DnsLogs
    },
    {
        path: '/DomainList',
        component: DomainList
    },
    {
        path: '/Configs',
        component: Configs
    },
    {
        path: '/Others',
        component: Others
    },
    {
        path: '/About',
        component: About
    }
];

const router = createRouter({
    history: createWebHistory(),
    routes
});

export default router;