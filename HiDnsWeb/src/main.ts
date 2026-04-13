import './assets/main.css'

import { createApp } from 'vue'
import App from './App.vue'
import naive from "naive-ui";
import { createI18n } from 'vue-i18n'
import router from './router';

import en from './locales/en-US.json'
import zh from './locales/zh-CN.json'

// 导入语言环境文件
const messages = { en, zh }

// 关键：获取浏览器语言
const getBrowserLang = () => {
    const lang = navigator.language || 'zh-CN'
    return lang.startsWith('zh') ? 'zh-CN' : 'en-US'
}

// 获取用户保存的语言
const getUserLang = () => {
    return localStorage.getItem('uilang') || getBrowserLang()
}

// 创建i18n实例
const i18n = createI18n({
    legacy: false,
    locale: getUserLang(), // 自动匹配浏览器
    fallbackLocale: 'en-US', // 找不到语言时兜底
    messages, // 设置资源文件对象
})

//console.log('cur lang：', i18n.global.locale.value)

//createApp(App).mount('#app')

const app = createApp(App);
app.use(naive);
app.use(i18n);
app.use(router);
app.mount("#app");
