import { createRouter, createWebHistory } from 'vue-router';
import Login from '../components/Login.vue';
import Main from '../components/Main.vue';
import Menus from '../components/Menus.vue';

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
        path: '/menus',
        component: Menus
    }
];

const router = createRouter({
    history: createWebHistory(),
    routes
});

export default router;