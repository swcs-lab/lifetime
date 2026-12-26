import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { changeAdminPassword, fetchAuthMe, loginWithPassword } from '@/services/auth.service'

const TOKEN_KEY = 'lifetime_token'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(
    typeof localStorage !== 'undefined' ? localStorage.getItem(TOKEN_KEY) : null,
  )
  const mustChangePassword = ref(false)
  const verified = ref(false)

  const isAuthenticated = computed(() => Boolean(token.value))

  async function login(password: string) {
    const res = await loginWithPassword(password)
    token.value = res.token
    mustChangePassword.value = res.must_change_password
    verified.value = true
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(TOKEN_KEY, res.token)
    }
    return res
  }

  async function updatePassword(newPassword: string, confirmPassword: string) {
    const res = await changeAdminPassword(newPassword, confirmPassword)
    mustChangePassword.value = res.must_change_password
    return res
  }

  async function checkSession(): Promise<boolean> {
    if (!token.value) return false
    try {
      const me = await fetchAuthMe()
      mustChangePassword.value = me.must_change_password
      verified.value = true
      return me.authenticated
    } catch {
      logout()
      return false
    }
  }

  function logout() {
    token.value = null
    mustChangePassword.value = false
    verified.value = false
    if (typeof localStorage !== 'undefined') {
      localStorage.removeItem(TOKEN_KEY)
    }
  }

  return {
    token,
    mustChangePassword,
    verified,
    isAuthenticated,
    login,
    updatePassword,
    checkSession,
    logout,
  }
})
