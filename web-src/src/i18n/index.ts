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

// 获取浏览器语言：中文系一律归到 zh-CN，匹配不上默认英文
function getBrowserLang(): string {
  const lang = navigator.language || 'zh-CN'
  return lang.toLowerCase().startsWith('zh') ? 'zh-CN' : 'en-US'
}

// 语言设置：auto（跟随浏览器）或显式指定语言
export type LangSetting = 'auto' | 'zh-CN' | 'en-US'

// 读取用户保存的语言设置；未保存或保存值为 auto 时视为跟随浏览器
export function getLangSetting(): LangSetting {
  const saved = localStorage.getItem('uilang')
  return saved === 'zh-CN' || saved === 'en-US' ? saved : 'auto'
}

// 初始语言：用户显式保存的语言优先，否则跟随浏览器语言
export function getInitialLang(): string {
  const setting = getLangSetting()
  return setting === 'auto' ? getBrowserLang() : setting
}

// 切换语言并持久化；auto 表示清除偏好、重新跟随浏览器
export function switchLang(lang: string): void {
  if (lang === 'auto') {
    localStorage.removeItem('uilang')
    i18n.global.locale.value = getBrowserLang() as 'zh-CN' | 'en-US'
  } else {
    localStorage.setItem('uilang', lang)
    i18n.global.locale.value = lang as 'zh-CN' | 'en-US'
  }
  document.documentElement.setAttribute('lang', i18n.global.locale.value as string)
}

const i18n = createI18n({
  legacy: false,
  locale: getInitialLang(),
  fallbackLocale: 'en-US',
  messages
})

export default i18n
