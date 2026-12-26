<script setup lang="ts">
import { X } from 'lucide-vue-next'
import { ref, watch } from 'vue'
import type { AdminMonitor, MonitorPayload } from '@/services/admin.service'

interface Props {
  open: boolean
  editing?: AdminMonitor | null
  saving?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  editing: null,
  saving: false,
})

const emit = defineEmits<{
  close: []
  save: [payload: MonitorPayload]
}>()

const name = ref('')
const type = ref<MonitorPayload['type']>('http')
const target = ref('')
const intervalSeconds = ref(60)
const timeoutMs = ref(10000)
const retries = ref(2)
const expectedStatus = ref(200)
const keyword = ref('')
const groupName = ref('Core Services')
const errorMsg = ref('')

watch(
  () => [props.open, props.editing] as const,
  ([isOpen, item]) => {
    if (!isOpen) return
    errorMsg.value = ''
    if (item) {
      name.value = item.name
      type.value = (item.type as MonitorPayload['type']) || 'http'
      target.value = item.target
      intervalSeconds.value = item.interval_seconds
      timeoutMs.value = item.timeout_ms
      retries.value = item.retries
      expectedStatus.value = item.expected_status
      keyword.value = item.keyword ?? ''
      groupName.value = item.group_name || 'Core Services'
    } else {
      name.value = ''
      type.value = 'http'
      target.value = ''
      intervalSeconds.value = 60
      timeoutMs.value = 10000
      retries.value = 2
      expectedStatus.value = 200
      keyword.value = ''
      groupName.value = 'Core Services'
    }
  },
  { immediate: true },
)

function submit() {
  if (!name.value.trim() || !target.value.trim()) {
    errorMsg.value = 'Name and Target are required.'
    return
  }
  emit('save', {
    name: name.value.trim(),
    type: type.value,
    target: target.value.trim(),
    interval_seconds: Number(intervalSeconds.value) || 60,
    timeout_ms: Number(timeoutMs.value) || 10000,
    retries: Number(retries.value) || 2,
    expected_status: Number(expectedStatus.value) || 200,
    keyword: keyword.value.trim() || undefined,
    group_name: groupName.value.trim() || 'Monitors',
  })
}
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
    @click.self="emit('close')"
  >
    <div class="w-full max-w-lg rounded-xl bg-white border border-[#e5e5e5] shadow-xl overflow-hidden">
      <div class="px-5 py-4 border-b border-[#e5e5e5] flex items-center justify-between">
        <h2 class="text-[17px] font-bold text-[#131a26]">
          {{ editing ? 'Edit Server Monitor' : 'Add Server Monitor' }}
        </h2>
        <button
          type="button"
          class="p-1 rounded-lg text-[#687790] hover:text-[#131a26] cursor-pointer"
          @click="emit('close')"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <form class="p-5 space-y-4 max-h-[80vh] overflow-y-auto" @submit.prevent="submit">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-[12px] font-medium text-[#131a26] mb-1">Display Name</label>
            <input
              v-model="name"
              type="text"
              placeholder="e.g. Production API"
              class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[13px] focus:border-[#10b981] focus:outline-none"
            />
          </div>

          <div>
            <label class="block text-[12px] font-medium text-[#131a26] mb-1">Probe Type</label>
            <select
              v-model="type"
              class="w-full rounded-lg border border-[#e5e5e5] bg-white px-3 py-2 text-[13px] focus:border-[#10b981] focus:outline-none"
            >
              <option value="http">HTTP(s)</option>
              <option value="tcp">TCP Port</option>
              <option value="dns">DNS Lookup</option>
              <option value="ping">Ping</option>
              <option value="heartbeat">Heartbeat / Push</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block text-[12px] font-medium text-[#131a26] mb-1">
            Target (URL, Host:Port, or Domain)
          </label>
          <input
            v-model="target"
            type="text"
            placeholder="https://api.example.com/health"
            class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[13px] focus:border-[#10b981] focus:outline-none"
          />
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-3 gap-4">
          <div>
            <label class="block text-[12px] font-medium text-[#131a26] mb-1">Interval (sec)</label>
            <input
              v-model.number="intervalSeconds"
              type="number"
              min="10"
              class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[13px]"
            />
          </div>
          <div>
            <label class="block text-[12px] font-medium text-[#131a26] mb-1">Timeout (ms)</label>
            <input
              v-model.number="timeoutMs"
              type="number"
              min="500"
              class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[13px]"
            />
          </div>
          <div class="col-span-2 sm:col-span-1">
            <label class="block text-[12px] font-medium text-[#131a26] mb-1">Retries</label>
            <input
              v-model.number="retries"
              type="number"
              min="0"
              max="10"
              class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[13px]"
            />
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-[12px] font-medium text-[#131a26] mb-1">Group</label>
            <input
              v-model="groupName"
              type="text"
              class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[13px]"
            />
          </div>
          <div v-if="type === 'http'">
            <label class="block text-[12px] font-medium text-[#131a26] mb-1">Keyword (optional)</label>
            <input
              v-model="keyword"
              type="text"
              placeholder="e.g. ok"
              class="w-full rounded-lg border border-[#e5e5e5] px-3 py-2 text-[13px]"
            />
          </div>
        </div>

        <div
          v-if="errorMsg"
          class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[12px] text-[#df484a]"
        >
          {{ errorMsg }}
        </div>

        <div class="flex items-center justify-end gap-2 pt-2 border-t border-[#e5e5e5]">
          <button
            type="button"
            class="px-4 py-2 rounded-lg border border-[#e5e5e5] text-[13px] font-medium text-[#687790] hover:text-[#131a26] cursor-pointer"
            @click="emit('close')"
          >
            Cancel
          </button>
          <button
            type="submit"
            :disabled="saving"
            class="px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white text-[13px] font-medium cursor-pointer"
          >
            {{ saving ? 'Saving...' : editing ? 'Save Changes' : 'Create Monitor' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
