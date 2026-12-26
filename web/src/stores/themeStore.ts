import { defineStore } from 'pinia'
import { ref } from 'vue'

const THEME_KEY = 'lifetime_theme'

export const useThemeStore = defineStore('theme', () => {
  const saved = typeof localStorage !== 'undefined' ? localStorage.getItem(THEME_KEY) : null
  const isDark = ref(saved === 'dark')

  function applyTheme(dark: boolean) {
    if (typeof document !== 'undefined') {
      document.documentElement.classList.toggle('dark', dark)
    }
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(THEME_KEY, dark ? 'dark' : 'light')
    }
  }

  function toggleDark() {
    isDark.value = !isDark.value
    applyTheme(isDark.value)
  }

  applyTheme(isDark.value)

  return {
    isDark,
    toggleDark,
  }
})
