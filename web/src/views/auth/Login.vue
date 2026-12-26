<script setup lang="ts">
defineOptions({ name: 'AuthLoginPage' })
import { Eye, EyeOff, KeyRound, Lock, Moon, ShieldCheck, Smartphone, Sun } from 'lucide-vue-next'
import { nextTick, onMounted, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { z } from 'zod'
import logoSvg from '@/assets/logo.svg'
import { useAuthStore } from '@/stores/authStore'
import { useThemeStore } from '@/stores/themeStore'

const router = useRouter()
const authStore = useAuthStore()
const themeStore = useThemeStore()

const password = ref('')
const showPassword = ref(false)

const pendingTotpToken = ref('')
const totpCode = ref('')
const totpInput = ref<HTMLInputElement | null>(null)

const newPassword = ref('')
const confirmPassword = ref('')
const showNewPassword = ref(false)
const showConfirmPassword = ref(false)
const newPasswordInput = ref<HTMLInputElement | null>(null)

const errorMsg = ref('')
const loading = ref(false)

const changeSchema = z
  .object({
    newPassword: z.string().min(8, 'New password must be at least 8 characters'),
    confirmPassword: z.string().min(8, 'Confirm password must be at least 8 characters'),
  })
  .refine((d) => d.newPassword === d.confirmPassword, {
    message: 'New password and confirm password do not match',
  })

async function focusNewPassword() {
  await nextTick()
  newPasswordInput.value?.focus()
}

watch(
  () => authStore.isAuthenticated && authStore.mustChangePassword,
  (isChangeStep) => {
    if (isChangeStep) {
      void focusNewPassword()
    }
  },
)

onMounted(async () => {
  if (authStore.isAuthenticated) {
    const ok = await authStore.checkSession()
    if (ok && !authStore.mustChangePassword) {
      await router.replace('/app/dashboard')
    } else if (ok && authStore.mustChangePassword) {
      await focusNewPassword()
    }
  }
})

async function handleLogin() {
  errorMsg.value = ''
  if (!password.value) {
    errorMsg.value = 'Password is required'
    return
  }
  loading.value = true
  try {
    const res = await authStore.login(password.value)
    if (res.requires_totp && res.totp_token) {
      pendingTotpToken.value = res.totp_token
      totpCode.value = ''
      await nextTick()
      totpInput.value?.focus()
      return
    }
    if (res.must_change_password) {
      await focusNewPassword()
      return
    }
    await router.push('/app/dashboard')
  } catch {
    errorMsg.value = 'Incorrect password. Please try again.'
  } finally {
    loading.value = false
  }
}

async function handleVerifyTotp() {
  errorMsg.value = ''
  const code = totpCode.value.trim()
  if (code.length !== 6) {
    errorMsg.value = 'Please enter the 6-digit authenticator code'
    return
  }
  loading.value = true
  try {
    const res = await authStore.verifyTotp(pendingTotpToken.value, code)
    pendingTotpToken.value = ''
    if (res.must_change_password) {
      await focusNewPassword()
      return
    }
    await router.push('/app/dashboard')
  } catch {
    errorMsg.value = 'Invalid or expired 6-digit code. Please try again.'
  } finally {
    loading.value = false
  }
}

function resetToPasswordStep() {
  pendingTotpToken.value = ''
  totpCode.value = ''
  errorMsg.value = ''
}

async function handleChangePassword() {
  errorMsg.value = ''
  const parsed = changeSchema.safeParse({
    newPassword: newPassword.value,
    confirmPassword: confirmPassword.value,
  })
  if (!parsed.success) {
    errorMsg.value = parsed.error.issues[0]?.message ?? 'Invalid password input'
    return
  }
  loading.value = true
  try {
    await authStore.updatePassword(newPassword.value, confirmPassword.value)
    await router.push('/app/dashboard')
  } catch {
    errorMsg.value = 'Failed to update password. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div
    class="min-h-screen bg-[#f8f9fb] dark:bg-[#0b0f17] flex flex-col justify-center items-center px-4 py-8 relative"
  >
    <!-- Top-Right Dark Mode Toggle -->
    <button
      type="button"
      :title="themeStore.isDark ? 'Switch to Light Mode' : 'Switch to Dark Mode'"
      class="fixed top-4 right-4 p-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] text-[#687790] dark:text-[#e2e8f0] hover:text-[#131a26] dark:hover:text-white transition-colors cursor-pointer"
      @click="themeStore.toggleDark()"
    >
      <Sun v-if="themeStore.isDark" class="w-4 h-4 text-[#f59e0b]" />
      <Moon v-else class="w-4 h-4" />
    </button>

    <div class="w-full max-w-md">
      <!-- Brand -->
      <div class="flex flex-col items-center mb-6 text-center">
        <RouterLink to="/" class="flex items-center gap-2.5 mb-2">
          <img
            :src="logoSvg"
            alt="Lifetime Logo"
            class="w-10 h-10 rounded-xl object-cover shadow-sm"
          />
          <span class="text-[22px] font-bold tracking-tight text-[#131a26] dark:text-white">
            Lifetime
          </span>
        </RouterLink>
        <p class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
          SWCS Foundation · Self-Hosted Uptime Monitor
        </p>
      </div>

      <!-- Card -->
      <div class="status-card p-6 sm:p-8">
        <!-- Step 1B: TOTP 2FA Verification -->
        <template v-if="pendingTotpToken && !authStore.isAuthenticated">
          <div class="flex items-center gap-2 mb-1">
            <Smartphone class="w-4 h-4 text-[#10b981]" />
            <h1 class="text-[18px] font-bold text-[#131a26] dark:text-white">
              Two-Factor Verification
            </h1>
          </div>
          <p class="text-[13px] text-[#687790] dark:text-[#94a3b8] mb-5">
            Enter the 6-digit code from your authenticator app to complete sign in.
          </p>

          <form class="space-y-4" @submit.prevent="handleVerifyTotp">
            <div>
              <label
                for="login-totp"
                class="block text-[13px] font-medium text-[#131a26] dark:text-white mb-1.5"
              >
                Authenticator Code <span class="text-[#df484a]">*</span>
              </label>
              <input
                id="login-totp"
                ref="totpInput"
                v-model="totpCode"
                type="text"
                inputmode="numeric"
                maxlength="6"
                autocomplete="one-time-code"
                placeholder="000000"
                class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3.5 py-2.5 text-center tracking-[0.35em] font-mono text-[18px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
              />
            </div>

            <div
              v-if="errorMsg"
              class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[13px] text-[#df484a]"
            >
              {{ errorMsg }}
            </div>

            <button
              type="submit"
              :disabled="loading"
              class="w-full rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white font-medium py-2.5 text-[14px] transition-colors cursor-pointer"
            >
              {{ loading ? 'Verifying...' : 'Verify & Sign In' }}
            </button>

            <button
              type="button"
              class="w-full text-center text-[12px] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
              @click="resetToPasswordStep"
            >
              ← Use a different password
            </button>
          </form>
        </template>

        <!-- Step 1: Password-only Login -->
        <template v-else-if="!authStore.isAuthenticated || !authStore.mustChangePassword">
          <div class="flex items-center gap-2 mb-1">
            <Lock class="w-4 h-4 text-[#10b981]" />
            <h1 class="text-[18px] font-bold text-[#131a26] dark:text-white">Admin Sign In</h1>
          </div>
          <p class="text-[13px] text-[#687790] dark:text-[#94a3b8] mb-5">
            Enter your admin password to access the Lifetime control panel.
          </p>

          <form class="space-y-4" @submit.prevent="handleLogin">
            <div>
              <label
                for="login-password"
                class="block text-[13px] font-medium text-[#131a26] dark:text-white mb-1.5"
              >
                Password
              </label>
              <div class="relative">
                <input
                  id="login-password"
                  v-model="password"
                  :type="showPassword ? 'text' : 'password'"
                  autocomplete="current-password"
                  placeholder="Enter admin password"
                  class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3.5 py-2.5 pr-10 text-[14px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
                />
                <button
                  type="button"
                  tabindex="-1"
                  class="absolute right-2.5 top-1/2 -translate-y-1/2 text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
                  @click="showPassword = !showPassword"
                >
                  <EyeOff v-if="showPassword" class="w-4 h-4" />
                  <Eye v-else class="w-4 h-4" />
                </button>
              </div>
            </div>

            <div
              v-if="errorMsg"
              class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[13px] text-[#df484a]"
            >
              {{ errorMsg }}
            </div>

            <button
              type="submit"
              :disabled="loading"
              class="w-full rounded-lg bg-[#131a26] dark:bg-[#10b981] hover:bg-[#1f2937] dark:hover:bg-[#059669] disabled:opacity-60 text-white font-medium py-2.5 text-[14px] transition-colors cursor-pointer"
            >
              {{ loading ? 'Signing in...' : 'Sign In' }}
            </button>
          </form>
        </template>

        <!-- Step 2: Forced First-Time Password Change -->
        <template v-else>
          <div class="flex items-center gap-2 mb-1">
            <ShieldCheck class="w-5 h-5 text-[#10b981]" />
            <h1 class="text-[18px] font-bold text-[#131a26] dark:text-white">
              Set Your New Password
            </h1>
          </div>
          <p class="text-[13px] text-[#687790] dark:text-[#94a3b8] mb-5">
            You signed in with the default password. Please set a new password to secure your workspace.
          </p>

          <form class="space-y-4" @submit.prevent="handleChangePassword">
            <div>
              <label
                for="new-password"
                class="block text-[13px] font-medium text-[#131a26] dark:text-white mb-1.5"
              >
                New Password
              </label>
              <div class="relative">
                <input
                  id="new-password"
                  ref="newPasswordInput"
                  v-model="newPassword"
                  :type="showNewPassword ? 'text' : 'password'"
                  autocomplete="new-password"
                  placeholder="Minimum 8 characters"
                  class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3.5 py-2.5 pr-10 text-[14px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
                />
                <button
                  type="button"
                  tabindex="-1"
                  class="absolute right-2.5 top-1/2 -translate-y-1/2 text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
                  @click="showNewPassword = !showNewPassword"
                >
                  <EyeOff v-if="showNewPassword" class="w-4 h-4" />
                  <Eye v-else class="w-4 h-4" />
                </button>
              </div>
            </div>

            <div>
              <label
                for="confirm-password"
                class="block text-[13px] font-medium text-[#131a26] dark:text-white mb-1.5"
              >
                Confirm Password
              </label>
              <div class="relative">
                <input
                  id="confirm-password"
                  v-model="confirmPassword"
                  :type="showConfirmPassword ? 'text' : 'password'"
                  autocomplete="new-password"
                  placeholder="Re-enter new password"
                  class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3.5 py-2.5 pr-10 text-[14px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
                />
                <button
                  type="button"
                  tabindex="-1"
                  class="absolute right-2.5 top-1/2 -translate-y-1/2 text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
                  @click="showConfirmPassword = !showConfirmPassword"
                >
                  <EyeOff v-if="showConfirmPassword" class="w-4 h-4" />
                  <Eye v-else class="w-4 h-4" />
                </button>
              </div>
            </div>

            <div
              v-if="errorMsg"
              class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[13px] text-[#df484a]"
            >
              {{ errorMsg }}
            </div>

            <button
              type="submit"
              :disabled="loading"
              class="w-full rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white font-medium py-2.5 text-[14px] transition-colors inline-flex items-center justify-center gap-2 cursor-pointer"
            >
              <KeyRound class="w-4 h-4" />
              <span>{{ loading ? 'Updating...' : 'Save Password & Continue' }}</span>
            </button>
          </form>
        </template>
      </div>

      <div class="mt-5 text-center">
        <RouterLink
          to="/"
          class="text-[13px] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white"
        >
          ← Back to Public Status Page
        </RouterLink>
      </div>
    </div>
  </div>
</template>
