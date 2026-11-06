import { createI18n } from 'vue-i18n'

// 每种语言一个独立文件（需求约束）：新增语言 = 新增 json 文件 + 在 messages 注册
import zhCN from './zh-CN.json'
import enUS from './en-US.json'

export const SUPPORTED_LANGS = [
  { label: '中文', value: 'zh-CN' },
  { label: 'English', value: 'en-US' }
] as const

const messages = {
  'zh-CN': zhCN,
  'en-US': enUS
}

// 获取浏览器语言
function getBrowserLang(): string {
  const lang = navigator.language || 'zh-CN'
  return lang.toLowerCase().startsWith('zh') ? 'zh-CN' : 'en-US'
}

// 用户保存的语言优先，其次浏览器语言
export function getInitialLang(): string {
  return localStorage.getItem('uilang') || getBrowserLang()
}

// 切换语言并持久化
export function switchLang(lang: string): void {
  i18n.global.locale.value = lang as 'zh-CN' | 'en-US'
  localStorage.setItem('uilang', lang)
  document.documentElement.setAttribute('lang', lang)
}

const i18n = createI18n({
  legacy: false,
  locale: getInitialLang(),
  fallbackLocale: 'en-US',
  messages
})

export default i18n
