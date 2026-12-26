<script setup lang="ts">
import { ChevronDown, X } from 'lucide-vue-next'
import { ref, watch } from 'vue'
import { z } from 'zod'
import type { NotificationChannel, NotificationPayload } from '@/services/admin.service'

interface Props {
  open: boolean
  editing?: NotificationChannel | null
  saving?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  editing: null,
  saving: false,
})

const emit = defineEmits<{
  close: []
  save: [payload: NotificationPayload]
}>()

const name = ref('')
const type = ref<'discord' | 'telegram' | 'webhook'>('discord')
const webhookUrl = ref('')
const botToken = ref('')
const chatId = ref('')
const customUrl = ref('')
const customSecret = ref('')
const errorMsg = ref('')

watch(
  () => [props.open, props.editing] as const,
  ([isOpen, item]) => {
    if (!isOpen) return
    errorMsg.value = ''
    webhookUrl.value = ''
    botToken.value = ''
    chatId.value = ''
    customUrl.value = ''
    customSecret.value = ''

    if (item) {
      name.value = item.name
      type.value = item.type
      try {
        const parsed = JSON.parse(item.config_json) as Record<string, string>
        webhookUrl.value = parsed.webhook_url ?? ''
        botToken.value = parsed.bot_token ?? ''
        chatId.value = parsed.chat_id ?? ''
        customUrl.value = parsed.url ?? ''
        customSecret.value = parsed.secret ?? ''
      } catch {
        // ignore invalid json
      }
    } else {
      name.value = ''
      type.value = 'discord'
    }
  },
  { immediate: true },
)

function submit() {
  errorMsg.value = ''
  const nameCheck = z.string().trim().min(2, 'Channel name is required').safeParse(name.value)
  if (!nameCheck.success) {
    errorMsg.value = nameCheck.error.issues[0]?.message ?? 'Invalid name'
    return
  }

  let config: Record<string, string> = {}
  if (type.value === 'discord') {
    const urlCheck = z.string().trim().url('Discord Webhook URL must be valid').safeParse(webhookUrl.value)
    if (!urlCheck.success) {
      errorMsg.value = urlCheck.error.issues[0]?.message ?? 'Invalid Discord URL'
      return
    }
    config = { webhook_url: urlCheck.data }
  } else if (type.value === 'telegram') {
    const tgCheck = z
      .object({
        bot_token: z.string().trim().min(10, 'Telegram Bot Token is required'),
        chat_id: z.string().trim().min(1, 'Telegram Chat ID is required'),
      })
      .safeParse({ bot_token: botToken.value, chat_id: chatId.value })
    if (!tgCheck.success) {
      errorMsg.value = tgCheck.error.issues[0]?.message ?? 'Invalid Telegram config'
      return
    }
    config = tgCheck.data
  } else {
    const whCheck = z.string().trim().url('Webhook URL must be valid').safeParse(customUrl.value)
    if (!whCheck.success) {
      errorMsg.value = whCheck.error.issues[0]?.message ?? 'Invalid Webhook URL'
      return
    }
    config = { url: whCheck.data, secret: customSecret.value.trim() }
  }

  emit('save', {
    name: nameCheck.data,
    type: type.value,
    config,
  })
}
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
  >
    <div
      class="w-full max-w-md rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] shadow-xl overflow-hidden"
    >
      <div
        class="px-5 py-4 border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between"
      >
        <h2 class="text-[17px] font-bold text-[#131a26] dark:text-white">
          {{ editing ? 'Edit Notification Channel' : 'Add Notification Channel' }}
        </h2>
        <button
          type="button"
          class="p-1 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
          @click="emit('close')"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <form class="p-5 space-y-4" @submit.prevent="submit">
        <div>
          <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
            Channel Name <span class="text-[#df484a]">*</span>
          </label>
          <input
            v-model="name"
            type="text"
            placeholder="e.g. Ops Discord Alerts"
            class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
          />
        </div>

        <div>
          <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
            Provider <span class="text-[#df484a]">*</span>
          </label>
          <div class="relative">
            <select
              v-model="type"
              class="appearance-none w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] pl-3 pr-9 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none cursor-pointer"
            >
              <option value="discord">Discord Bot (Webhook)</option>
              <option value="telegram">Telegram Bot</option>
              <option value="webhook">Custom Webhook</option>
            </select>
            <ChevronDown
              class="w-4 h-4 text-[#687790] dark:text-[#94a3b8] pointer-events-none absolute right-3 top-1/2 -translate-y-1/2"
            />
          </div>
        </div>

        <div v-if="type === 'discord'">
          <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
            Discord Webhook URL <span class="text-[#df484a]">*</span>
          </label>
          <input
            v-model="webhookUrl"
            type="url"
            placeholder="https://discord.com/api/webhooks/..."
            class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
          />
        </div>

        <template v-else-if="type === 'telegram'">
          <div>
            <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
              Bot Token <span class="text-[#df484a]">*</span>
            </label>
            <input
              v-model="botToken"
              type="text"
              placeholder="123456:ABC-DEF..."
              class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
            />
          </div>
          <div>
            <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
              Chat ID <span class="text-[#df484a]">*</span>
            </label>
            <input
              v-model="chatId"
              type="text"
              placeholder="-1001234567890"
              class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
            />
          </div>
        </template>

        <template v-else>
          <div>
            <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
              Webhook URL <span class="text-[#df484a]">*</span>
            </label>
            <input
              v-model="customUrl"
              type="url"
              placeholder="https://hooks.example.com/lifetime"
              class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
            />
          </div>
          <div>
            <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1">
              Signing Secret (optional)
            </label>
            <input
              v-model="customSecret"
              type="text"
              placeholder="Sent in X-Lifetime-Secret header"
              class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
            />
          </div>
        </template>

        <div
          v-if="errorMsg"
          class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[12px] text-[#df484a]"
        >
          {{ errorMsg }}
        </div>

        <div
          class="flex items-center justify-end gap-2 pt-2 border-t border-[#e5e5e5] dark:border-[#243044]"
        >
          <button
            type="button"
            class="px-4 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] font-medium text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
            @click="emit('close')"
          >
            Cancel
          </button>
          <button
            type="submit"
            :disabled="saving"
            class="px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white text-[13px] font-medium cursor-pointer"
          >
            {{ saving ? 'Saving...' : editing ? 'Save Changes' : 'Add Channel' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
