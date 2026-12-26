<script setup lang="ts">
defineOptions({ name: 'AppSettingsPage' })
import { Check, KeyRound, Save, ShieldCheck } from 'lucide-vue-next'
import { onMounted, ref } from 'vue'
import { z } from 'zod'
import { updateSiteSettings } from '@/services/admin.service'
import { disableTOTP, enableTOTP, fetchTOTPStatus, setupTOTP } from '@/services/auth.service'
import { http, parseResponse } from '@/services/http'
import { generateTotpQrDataUrl } from '@/services/totp'
import { useAuthStore } from '@/stores/authStore'

const authStore = useAuthStore()

const siteTitle = ref('Lifetime Status')
const siteMsg = ref('')

const newPassword = ref('')
const confirmPassword = ref('')
const passMsg = ref('')
const passError = ref('')

const totpEnabled = ref(false)
const totpSetupMode = ref(false)
const totpSecret = ref('')
const totpQrDataUrl = ref('')
const totpCode = ref('')
const totpMsg = ref('')
const totpError = ref('')
const totpLoading = ref(false)

const passwordSchema = z
  .object({
    newPassword: z.string().min(8, 'Password must be at least 8 characters'),
    confirmPassword: z.string().min(8),
  })
  .refine((d) => d.newPassword === d.confirmPassword, {
    message: 'Passwords do not match',
  })

onMounted(async () => {
  try {
    const res = await parseResponse(
      http.get('public/settings').json(),
      z.object({
        success: z.boolean(),
        data: z.object({ site_title: z.string() }),
      }),
    )
    siteTitle.value = res.data.site_title
  } catch {
    // fallback default
  }

  try {
    const status = await fetchTOTPStatus()
    totpEnabled.value = status.enabled
  } catch {
    // fallback disabled
  }
})

async function handleToggleTotp() {
  totpMsg.value = ''
  totpError.value = ''

  if (totpEnabled.value) {
    totpLoading.value = true
    try {
      await disableTOTP()
      totpEnabled.value = false
      totpSetupMode.value = false
      totpSecret.value = ''
      totpQrDataUrl.value = ''
      totpCode.value = ''
      totpMsg.value = 'Two-factor authentication has been disabled.'
    } catch {
      totpError.value = 'Failed to disable two-factor authentication.'
    } finally {
      totpLoading.value = false
    }
    return
  }

  if (totpSetupMode.value) {
    totpSetupMode.value = false
    totpSecret.value = ''
    totpQrDataUrl.value = ''
    totpCode.value = ''
    return
  }

  totpLoading.value = true
  try {
    const setup = await setupTOTP()
    totpSecret.value = setup.secret
    totpQrDataUrl.value = await generateTotpQrDataUrl(setup.otpauth_url)
    totpSetupMode.value = true
    totpCode.value = ''
  } catch {
    totpError.value = 'Failed to generate TOTP setup QR code.'
  } finally {
    totpLoading.value = false
  }
}

async function confirmEnableTotp() {
  totpMsg.value = ''
  totpError.value = ''
  const code = totpCode.value.trim()
  if (code.length !== 6) {
    totpError.value = 'Please enter the 6-digit code from your authenticator app.'
    return
  }
  totpLoading.value = true
  try {
    await enableTOTP(totpSecret.value, code)
    totpEnabled.value = true
    totpSetupMode.value = false
    totpSecret.value = ''
    totpQrDataUrl.value = ''
    totpCode.value = ''
    totpMsg.value = 'Two-factor authentication enabled successfully.'
  } catch {
    totpError.value = 'Invalid 6-digit verification code. Please try again.'
  } finally {
    totpLoading.value = false
  }
}

async function saveTitle() {
  siteMsg.value = ''
  await updateSiteSettings(siteTitle.value.trim() || 'Lifetime Status')
  siteMsg.value = 'Status page title saved.'
}

async function savePassword() {
  passMsg.value = ''
  passError.value = ''
  const parsed = passwordSchema.safeParse({
    newPassword: newPassword.value,
    confirmPassword: confirmPassword.value,
  })
  if (!parsed.success) {
    passError.value = parsed.error.issues[0]?.message ?? 'Invalid password'
    return
  }
  await authStore.updatePassword(newPassword.value, confirmPassword.value)
  newPassword.value = ''
  confirmPassword.value = ''
  passMsg.value = 'Admin password updated successfully.'
}
</script>

<template>
  <div class="space-y-6 max-w-2xl">
    <div>
      <h1 class="text-[22px] font-bold text-[#131a26] dark:text-white">Settings</h1>
      <p class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
        Configure your status page identity and admin security.
      </p>
    </div>

    <!-- General Settings -->
    <div class="status-card p-5 space-y-4">
      <h2 class="text-[16px] font-bold text-[#131a26] dark:text-white">Public Status Page</h2>
      <form class="space-y-3" @submit.prevent="saveTitle">
        <div>
          <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
            Site Title <span class="text-[#df484a]">*</span>
          </label>
          <input
            v-model="siteTitle"
            type="text"
            class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[14px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
          />
        </div>
        <div v-if="siteMsg" class="text-[12px] text-[#26b859] flex items-center gap-1">
          <Check class="w-3.5 h-3.5" /> {{ siteMsg }}
        </div>
        <button
          type="submit"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#131a26] dark:bg-[#1e293b] dark:border dark:border-[#334155] hover:bg-[#1f2937] dark:hover:bg-[#334155] text-white text-[13px] font-medium cursor-pointer"
        >
          <Save class="w-4 h-4" />
          <span>Save Title</span>
        </button>
      </form>
    </div>

    <!-- Two-Factor Authentication (TOTP) -->
    <div class="status-card p-5 space-y-4">
      <div class="flex items-center justify-between gap-4">
        <div>
          <div class="flex items-center gap-2">
            <ShieldCheck class="w-4 h-4 text-[#10b981]" />
            <h2 class="text-[16px] font-bold text-[#131a26] dark:text-white">
              Two-Factor Authentication (TOTP)
            </h2>
          </div>
          <p class="text-[12px] text-[#687790] dark:text-[#94a3b8] mt-1">
            Require a 6-digit authenticator code when signing in to the admin panel.
          </p>
        </div>

        <button
          type="button"
          role="switch"
          :aria-checked="totpEnabled || totpSetupMode"
          :disabled="totpLoading"
          class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 focus:outline-none"
          :class="
            totpEnabled
              ? 'bg-[#10b981]'
              : totpSetupMode
                ? 'bg-[#f59e0b]'
                : 'bg-[#d1d5db] dark:bg-[#334155]'
          "
          @click="handleToggleTotp"
        >
          <span
            class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow transition duration-200"
            :class="totpEnabled || totpSetupMode ? 'translate-x-5' : 'translate-x-0'"
          />
        </button>
      </div>

      <div v-if="totpError" class="text-[12px] text-[#df484a]">{{ totpError }}</div>
      <div v-if="totpMsg" class="text-[12px] text-[#26b859] flex items-center gap-1">
        <Check class="w-3.5 h-3.5" /> {{ totpMsg }}
      </div>

      <div
        v-if="totpSetupMode"
        class="pt-3 border-t border-[#e5e5e5] dark:border-[#243044] space-y-4"
      >
        <div class="flex flex-col sm:flex-row gap-4 items-start sm:items-center">
          <img
            v-if="totpQrDataUrl"
            :src="totpQrDataUrl"
            alt="TOTP QR Code"
            class="w-36 h-36 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white p-1.5 shrink-0"
          />
          <div class="space-y-2 text-[12px] text-[#687790] dark:text-[#94a3b8]">
            <p class="font-medium text-[#131a26] dark:text-white">
              1. Scan this QR code with Google Authenticator, Authy, or 1Password.
            </p>
            <p>Or enter this secret key manually:</p>
            <code
              class="inline-block px-2.5 py-1 rounded bg-[#f1f4f8] dark:bg-[#0b0f17] border border-[#e5e5e5] dark:border-[#243044] text-[#131a26] dark:text-white font-mono text-[12px] break-all"
            >
              {{ totpSecret }}
            </code>
          </div>
        </div>

        <form class="space-y-3" @submit.prevent="confirmEnableTotp">
          <div>
            <label
              for="totp-verify-code"
              class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1"
            >
              2. Verification Code <span class="text-[#df484a]">*</span>
            </label>
            <input
              id="totp-verify-code"
              v-model="totpCode"
              type="text"
              inputmode="numeric"
              maxlength="6"
              placeholder="Enter 6-digit code"
              class="w-full max-w-xs rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 font-mono text-[14px] tracking-[0.2em] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
            />
          </div>
          <button
            type="submit"
            :disabled="totpLoading"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white text-[13px] font-medium cursor-pointer"
          >
            <ShieldCheck class="w-4 h-4" />
            <span>{{ totpLoading ? 'Verifying...' : 'Verify & Enable 2FA' }}</span>
          </button>
        </form>
      </div>
    </div>

    <!-- Security Settings -->
    <div class="status-card p-5 space-y-4">
      <h2 class="text-[16px] font-bold text-[#131a26] dark:text-white">Change Admin Password</h2>
      <form class="space-y-3" @submit.prevent="savePassword">
        <div>
          <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
            New Password <span class="text-[#df484a]">*</span>
          </label>
          <input
            v-model="newPassword"
            type="password"
            placeholder="Minimum 8 characters"
            class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[14px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
          />
        </div>
        <div>
          <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
            Confirm Password <span class="text-[#df484a]">*</span>
          </label>
          <input
            v-model="confirmPassword"
            type="password"
            placeholder="Re-enter new password"
            class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[14px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
          />
        </div>
        <div v-if="passError" class="text-[12px] text-[#df484a]">{{ passError }}</div>
        <div v-if="passMsg" class="text-[12px] text-[#26b859] flex items-center gap-1">
          <Check class="w-3.5 h-3.5" /> {{ passMsg }}
        </div>
        <button
          type="submit"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] text-white text-[13px] font-medium cursor-pointer"
        >
          <KeyRound class="w-4 h-4" />
          <span>Update Password</span>
        </button>
      </form>
    </div>
  </div>
</template>
