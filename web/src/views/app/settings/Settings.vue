<script setup lang="ts">
defineOptions({ name: 'AppSettingsPage' })
import { Check, KeyRound, Save } from 'lucide-vue-next'
import { onMounted, ref } from 'vue'
import { z } from 'zod'
import { updateSiteSettings } from '@/services/admin.service'
import { http, parseResponse } from '@/services/http'
import { useAuthStore } from '@/stores/authStore'

const authStore = useAuthStore()

const siteTitle = ref('Lifetime Status')
const siteMsg = ref('')

const newPassword = ref('')
const confirmPassword = ref('')
const passMsg = ref('')
const passError = ref('')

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
})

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
      <h1 class="text-[22px] font-bold text-[#131a26]">Settings</h1>
      <p class="text-[13px] text-[#687790]">Configure your status page identity and admin security.</p>
    </div>

    <!-- General Settings -->
    <div class="status-card p-5 space-y-4">
      <h2 class="text-[16px] font-bold text-[#131a26]">Public Status Page</h2>
      <form class="space-y-3" @submit.prevent="saveTitle">
        <div>
          <label class="block text-[12px] font-medium text-[#131a26] mb-1">Site Title</label>
          <input
            v-model="siteTitle"
            type="text"
            class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[14px] focus:border-[#10b981] focus:outline-none"
          />
        </div>
        <div v-if="siteMsg" class="text-[12px] text-[#26b859] flex items-center gap-1">
          <Check class="w-3.5 h-3.5" /> {{ siteMsg }}
        </div>
        <button
          type="submit"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#131a26] hover:bg-[#1f2937] text-white text-[13px] font-medium cursor-pointer"
        >
          <Save class="w-4 h-4" />
          <span>Save Title</span>
        </button>
      </form>
    </div>

    <!-- Security Settings -->
    <div class="status-card p-5 space-y-4">
      <h2 class="text-[16px] font-bold text-[#131a26]">Change Admin Password</h2>
      <form class="space-y-3" @submit.prevent="savePassword">
        <div>
          <label class="block text-[12px] font-medium text-[#131a26] mb-1">New Password</label>
          <input
            v-model="newPassword"
            type="password"
            placeholder="Minimum 8 characters"
            class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[14px] focus:border-[#10b981] focus:outline-none"
          />
        </div>
        <div>
          <label class="block text-[12px] font-medium text-[#131a26] mb-1">Confirm Password</label>
          <input
            v-model="confirmPassword"
            type="password"
            placeholder="Re-enter new password"
            class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[14px] focus:border-[#10b981] focus:outline-none"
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
