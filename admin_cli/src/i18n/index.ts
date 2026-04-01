import { createI18n } from 'vue-i18n'
import zhCN from './locales/zh-CN'
import enUS from './locales/en-US'

// 语言配置
export const locales = [
  { key: 'zh-CN', label: '简体中文', file: zhCN },
  { key: 'en-US', label: 'English', file: enUS },
] as const

export type LocaleKey = typeof locales[number]['key']

// 构建 messages 对象
const messages: Record<LocaleKey, typeof zhCN> = {
  'zh-CN': zhCN,
  'en-US': enUS,
}

// 获取浏览器默认语言
export function getBrowserLocale(): LocaleKey {
  const browserLang = navigator.language
  if (browserLang.startsWith('zh')) {
    return 'zh-CN'
  }
  return 'en-US'
}

// 获取本地存储的语言设置
export function getStoredLocale(): LocaleKey | null {
  const stored = localStorage.getItem('locale')
  if (stored && (stored === 'zh-CN' || stored === 'en-US')) {
    return stored
  }
  return null
}

// 保存语言设置到本地存储
export function setStoredLocale(locale: LocaleKey): void {
  localStorage.setItem('locale', locale)
}

// 创建 i18n 实例
const i18n = createI18n({
  legacy: false,
  locale: getStoredLocale() || getBrowserLocale(),
  fallbackLocale: 'zh-CN',
  messages,
  silentTranslationWarn: true,
  missingWarn: false,
  silentFallbackWarn: true,
})

export default i18n
