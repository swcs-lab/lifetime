<script setup lang="ts">
defineOptions({ name: 'StatusIntegrationPage' })
import { useQuery, useQueryCache } from '@pinia/colada'
import { ArrowLeft, ChevronDown, Code2, KeyRound, Play, X } from 'lucide-vue-next'
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import CodeEditor from '@/components/common/CodeEditor.vue'
import StatusFooter from '@/components/status/StatusFooter.vue'
import StatusHeader from '@/components/status/StatusHeader.vue'
import { createApiKey, listApiKeys } from '@/services/admin.service'
import { useAuthStore } from '@/stores/authStore'

const authStore = useAuthStore()
const queryCache = useQueryCache()

const isLoggedIn = computed(() => authStore.isAuthenticated && !authStore.mustChangePassword)

const { data: apiKeys } = useQuery({
  key: () => ['integration-api-keys'],
  query: () => listApiKeys(),
  enabled: () => isLoggedIn.value,
})

const manualApiKey = ref('')
const legacyTokenInput = ref('')
const selectedKeyId = ref('')
const plainKeyMap = ref<Record<string, string>>({})

const selectedKeyRecord = computed(() =>
  apiKeys.value?.find((k) => k.id === selectedKeyId.value) ?? null,
)

const needsLegacyTokenInput = computed(() => {
  if (!isLoggedIn.value || !selectedKeyRecord.value) return false
  if (plainKeyMap.value[selectedKeyRecord.value.id]) return false
  return !selectedKeyRecord.value.key_value
})

watch(
  () => apiKeys.value,
  (list) => {
    if (list && list.length > 0 && !selectedKeyId.value) {
      selectedKeyId.value = list[0]!.id
    }
  },
  { immediate: true },
)

// Quick inline Add API Key modal (when logged in)
const quickKeyModalOpen = ref(false)
const quickKeyName = ref('')
const quickKeySaving = ref(false)
const quickKeyError = ref('')

function openQuickKeyModal() {
  quickKeyName.value = ''
  quickKeyError.value = ''
  quickKeyModalOpen.value = true
}

async function handleCreateQuickKey() {
  quickKeyError.value = ''
  const name = quickKeyName.value.trim()
  if (name.length < 2) {
    quickKeyError.value = 'API Key name must be at least 2 characters'
    return
  }
  quickKeySaving.value = true
  try {
    const res = await createApiKey(name)
    plainKeyMap.value[res.api_key.id] = res.plain_key
    selectedKeyId.value = res.api_key.id
    quickKeyModalOpen.value = false
    await queryCache.invalidateQueries({ key: ['integration-api-keys'] })
  } catch {
    quickKeyError.value = 'Failed to create API key.'
  } finally {
    quickKeySaving.value = false
  }
}

const activeToken = computed(() => {
  if (!isLoggedIn.value) {
    return manualApiKey.value.trim()
  }
  if (selectedKeyId.value && plainKeyMap.value[selectedKeyId.value]) {
    return plainKeyMap.value[selectedKeyId.value]!
  }
  if (selectedKeyRecord.value?.key_value) {
    return selectedKeyRecord.value.key_value
  }
  return legacyTokenInput.value.trim()
})

const loading = ref(false)
const errorMsg = ref('')
const submitted = ref(false)
const curlSnippet = ref('')
const jsonResponse = ref('')

const endpointUrl = computed(() => {
  const origin = typeof window !== 'undefined' ? window.location.origin : 'http://localhost:3000'
  return `${origin}/api/v1/integration/monitors`
})

async function handleSubmit() {
  errorMsg.value = ''
  const token = activeToken.value
  if (!token) {
    errorMsg.value = isLoggedIn.value
      ? 'Full API Key token is required. Click "Add API Key" to generate a new key or paste your full key.'
      : 'Please enter your API Key.'
    return
  }

  curlSnippet.value = `curl -sS \\\n  -H "Authorization: Bearer ${token}" \\\n  -H "Accept: application/json" \\\n  "${endpointUrl.value}"`

  loading.value = true
  try {
    const res = await fetch(endpointUrl.value, {
      headers: {
        Authorization: `Bearer ${token}`,
        Accept: 'application/json',
      },
    })
    const parsed = await res.json()
    jsonResponse.value = JSON.stringify(parsed, null, 2)
    submitted.value = true
    if (!res.ok) {
      errorMsg.value = parsed?.message ?? `Request returned HTTP ${res.status}`
    }
  } catch {
    errorMsg.value = 'Failed to reach integration endpoint.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <StatusHeader subtitle="API Integration" />

    <main class="max-w-[980px] w-full mx-auto px-4 flex-1">
      <div class="mb-4">
        <RouterLink
          to="/"
          class="inline-flex items-center gap-1.5 text-[13px] font-medium text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          <span>Back to status</span>
        </RouterLink>
      </div>

      <div class="status-card p-6 space-y-5">
        <div class="flex items-center gap-2.5">
          <Code2 class="w-5 h-5 text-[#10b981]" />
          <div>
            <h2 class="text-[19px] font-bold text-[#131a26] dark:text-white">API Integration</h2>
            <p class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
              Query real-time server & group status via JSON API using your API Key.
            </p>
          </div>
        </div>

        <form class="space-y-4" @submit.prevent="handleSubmit">
          <!-- Logged Out: Manual API Key Input -->
          <div v-if="!isLoggedIn">
            <label
              for="integration-api-key"
              class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1.5"
            >
              API Key <span class="text-[#df484a]">*</span>
            </label>
            <input
              id="integration-api-key"
              v-model="manualApiKey"
              type="password"
              placeholder="lt_live_..."
              class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3.5 py-2.5 text-[13px] font-mono text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
            />
          </div>

          <!-- Logged In: API Key Dropdown + Quick Add API Key -->
          <div v-else>
            <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1.5">
              Select API Key <span class="text-[#df484a]">*</span>
            </label>
            <div class="flex flex-wrap items-center gap-2">
              <div class="relative flex-1 min-w-[220px]">
                <select
                  v-model="selectedKeyId"
                  class="appearance-none w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] pl-3 pr-9 py-2.5 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none cursor-pointer"
                >
                  <option value="" disabled>Select registered API Key</option>
                  <option v-for="k in apiKeys" :key="k.id" :value="k.id">
                    {{ k.name }} ({{ k.key_prefix }}...)
                  </option>
                </select>
                <ChevronDown
                  class="w-4 h-4 text-[#687790] pointer-events-none absolute right-3 top-1/2 -translate-y-1/2"
                />
              </div>

              <button
                type="button"
                class="inline-flex items-center gap-1.5 px-3.5 py-2.5 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-[#f8f9fb] dark:bg-[#0b0f17] hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] text-[13px] font-medium text-[#131a26] dark:text-white cursor-pointer"
                @click="openQuickKeyModal"
              >
                <KeyRound class="w-4 h-4 text-[#10b981]" />
                <span>Add API Key</span>
              </button>
            </div>

            <div v-if="needsLegacyTokenInput" class="mt-3">
              <label
                for="integration-legacy-api-key"
                class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1"
              >
                Full API Key Token (legacy key) <span class="text-[#df484a]">*</span>
              </label>
              <input
                id="integration-legacy-api-key"
                v-model="legacyTokenInput"
                type="password"
                placeholder="Paste full lt_live_... token or click Add API Key"
                class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3.5 py-2 text-[13px] font-mono text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
              />
            </div>
          </div>

          <div
            v-if="errorMsg"
            class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[12px] text-[#df484a]"
          >
            {{ errorMsg }}
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white text-[13px] font-medium cursor-pointer"
          >
            <Play class="w-4 h-4" />
            <span>{{ loading ? 'Fetching...' : 'Submit' }}</span>
          </button>
        </form>

        <!-- Two Code Editors: 1. cURL, 2. Prettier JSON Response -->
        <div v-if="submitted" class="space-y-4 pt-4 border-t border-[#e5e5e5] dark:border-[#243044]">
          <div class="space-y-1.5">
            <h3 class="text-[13px] font-bold text-[#131a26] dark:text-white">cURL Request</h3>
            <CodeEditor :model-value="curlSnippet" language="shell" max-height="160px" />
          </div>

          <div class="space-y-1.5">
            <h3 class="text-[13px] font-bold text-[#131a26] dark:text-white">
              JSON Response (Prettier)
            </h3>
            <CodeEditor :model-value="jsonResponse" language="json" max-height="360px" />
          </div>
        </div>
      </div>
    </main>

    <!-- Quick Add API Key Sub-Modal -->
    <div
      v-if="quickKeyModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
    >
      <div
        class="w-full max-w-sm rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] shadow-xl overflow-hidden"
      >
        <div
          class="px-5 py-4 border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between"
        >
          <h3 class="text-[15px] font-bold text-[#131a26] dark:text-white">Quick Add API Key</h3>
          <button
            type="button"
            class="p-1 rounded-lg text-[#687790] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
            @click="quickKeyModalOpen = false"
          >
            <X class="w-4 h-4" />
          </button>
        </div>

        <form class="p-5 space-y-4" @submit.prevent="handleCreateQuickKey">
          <div>
            <label
              for="integration-quick-key-name"
              class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1"
            >
              Key Name <span class="text-[#df484a]">*</span>
            </label>
            <input
              id="integration-quick-key-name"
              v-model="quickKeyName"
              type="text"
              placeholder="e.g. Status Integration"
              class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
            />
          </div>

          <div
            v-if="quickKeyError"
            class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[12px] text-[#df484a]"
          >
            {{ quickKeyError }}
          </div>

          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] cursor-pointer"
              @click="quickKeyModalOpen = false"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="quickKeySaving"
              class="px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white text-[13px] font-medium cursor-pointer"
            >
              {{ quickKeySaving ? 'Saving...' : 'Create & Select' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <StatusFooter :simple="true" />
  </div>
</template>
