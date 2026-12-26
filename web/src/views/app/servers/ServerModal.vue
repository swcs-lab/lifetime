<script setup lang="ts">
import { X } from 'lucide-vue-next'
import { ref, watch } from 'vue'
import { z } from 'zod'
import type { AdminMonitor, MonitorPayload } from '@/services/admin.service'

interface Props {
  open: boolean
  groupId: number
  groupName?: string
  editing?: AdminMonitor | null
  saving?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  groupName: '',
  editing: null,
  saving: false,
})

const emit = defineEmits<{
  close: []
  save: [payload: MonitorPayload]
}>()

const serverSchema = z.object({
  name: z.string().trim().min(2, 'Display Name must be at least 2 characters').max(120),
  target: z
    .string()
    .trim()
    .url('URL must be valid (e.g. https://api.example.com/health)')
    .refine((val) => val.startsWith('http://') || val.startsWith('https://'), {
      message: 'URL must start with http:// or https://',
    }),
})

const name = ref('')
const target = ref('')
const errorMsg = ref('')

watch(
  () => [props.open, props.editing] as const,
  ([isOpen, item]) => {
    if (!isOpen) return
    errorMsg.value = ''
    if (item) {
      name.value = item.name
      target.value = item.target
    } else {
      name.value = ''
      target.value = ''
    }
  },
  { immediate: true },
)

function submit() {
  errorMsg.value = ''
  const parsed = serverSchema.safeParse({ name: name.value, target: target.value })
  if (!parsed.success) {
    errorMsg.value = parsed.error.issues[0]?.message ?? 'Invalid server input'
    return
  }
  emit('save', {
    group_id: props.editing?.group_id || props.groupId,
    name: parsed.data.name,
    target: parsed.data.target,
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
        <div>
          <h2 class="text-[17px] font-bold text-[#131a26] dark:text-white">
            {{ editing ? 'Edit Server' : 'Add Server' }}
          </h2>
          <p v-if="groupName" class="text-[12px] text-[#687790] dark:text-[#94a3b8]">
            Group: {{ groupName }}
          </p>
        </div>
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
          <label
            for="server-name"
            class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1"
          >
            Display Name <span class="text-[#df484a]">*</span>
          </label>
          <input
            id="server-name"
            v-model="name"
            type="text"
            placeholder="e.g. Production API"
            class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
          />
        </div>

        <div>
          <label
            for="server-url"
            class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1"
          >
            URL <span class="text-[#df484a]">*</span>
          </label>
          <input
            id="server-url"
            v-model="target"
            type="url"
            placeholder="https://api.example.com/health"
            class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
          />
        </div>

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
            {{ saving ? 'Saving...' : editing ? 'Save Changes' : 'Add Server' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
