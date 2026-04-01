import { ref, computed, watch } from 'vue'
import { defineStore } from 'pinia'
import i18n, { type LocaleKey, setStoredLocale, getStoredLocale, getBrowserLocale } from '@/i18n'

// 获取本地存储的 logo 显示设置
function getStoredShowLogo(): boolean {
  const stored = localStorage.getItem('showLogo')
  return stored !== null ? stored === 'true' : true
}

// 保存 logo 显示设置到本地存储
function setStoredShowLogo(value: boolean): void {
  localStorage.setItem('showLogo', String(value))
}

export const useSettingsStore = defineStore('settings', () => {
  // ========== 语言设置 ==========
  const i18nLocale = i18n.global.locale
  
  // 当前语言
  const currentLocale = ref<LocaleKey>(getStoredLocale() || getBrowserLocale())
  
  // 语言列表
  const localeOptions = [
    { value: 'zh-CN', label: '简体中文' },
    { value: 'en-US', label: 'English' },
  ] as const
  
  // 当前语言标签
  const currentLocaleLabel = computed(() => {
    return localeOptions.find(item => item.value === currentLocale.value)?.label || '简体中文'
  })
  
  // 切换语言
  function setLocale(locale: LocaleKey) {
    currentLocale.value = locale
    i18nLocale.value = locale
    setStoredLocale(locale)
  }
  
  // 监听语言变化并同步
  watch(currentLocale, (newLocale) => {
    if (i18nLocale.value !== newLocale) {
      i18nLocale.value = newLocale
    }
  })
  
  // ========== 主题设置 ==========
  const isDarkMode = ref(false)
  
  // 切换主题
  function toggleTheme() {
    isDarkMode.value = !isDarkMode.value
    updateTheme()
  }
  
  // 设置主题
  function setDarkMode(value: boolean) {
    isDarkMode.value = value
    updateTheme()
  }
  
  // 更新主题（可扩展）
  function updateTheme() {
    // 可以在这里添加切换 element-plus 主题的逻辑
    // 例如：document.documentElement.classList.toggle('dark', isDarkMode.value)
  }
  
  // ========== 布局设置 ==========
  // 是否显示侧边栏 logo
  const showLogo = ref<boolean>(getStoredShowLogo())
  
  // 设置是否显示 logo
  function setShowLogo(value: boolean) {
    showLogo.value = value
    setStoredShowLogo(value)
  }
  
  // 监听 logo 显示设置变化
  watch(showLogo, (newValue) => {
    setStoredShowLogo(newValue)
  })
  
  return {
    // 语言
    currentLocale,
    localeOptions,
    currentLocaleLabel,
    setLocale,
    
    // 主题
    isDarkMode,
    toggleTheme,
    setDarkMode,
    
    // 布局
    showLogo,
    setShowLogo,
  }
})
