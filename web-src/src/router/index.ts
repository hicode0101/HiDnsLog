import { createRouter, createWebHistory } from 'vue-router'
import { getToken } from '../api'

const routes = [
  {
    path: '/login',
    component: () => import('../views/LoginView.vue')
  },
  {
    //上下结构布局：顶部菜单 + 内容区（核心需求）
    path: '/',
    component: () => import('../layouts/AdminLayout.vue'),
    children: [
      { path: '', redirect: '/dnslogs' },
      { path: 'dnslogs', component: () => import('../views/DnsLogsView.vue') },
      { path: 'domains', component: () => import('../views/DomainListView.vue') },
      { path: 'httpsites', component: () => import('../views/HttpSitesView.vue') },
      { path: 'quickops', component: () => import('../views/QuickOpsView.vue') },
      { path: 'sys/users', component: () => import('../views/SysUsersView.vue') },
      { path: 'sys/logs', component: () => import('../views/SysLogsView.vue') },
      { path: 'sys/settings', component: () => import('../views/SysSettingsView.vue') },
      { path: 'console', component: () => import('../views/ConsoleLogsView.vue') },
      { path: 'serverinfo', component: () => import('../views/ServerInfoView.vue') },
      { path: 'help', component: () => import('../views/HelpView.vue') },
      { path: 'about', component: () => import('../views/AboutView.vue') }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/login'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

//路由守卫：未登录跳转登录页
router.beforeEach((to) => {
  if (to.path === '/login') {
    return true
  }

  const token = getToken()
  if (token && token.length > 0) {
    return true
  }
  return '/login'
})

export default router
