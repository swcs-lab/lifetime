<script setup lang="ts">
import { useQuery, useQueryCache } from '@pinia/colada'
import { ChevronDown, FolderPlus, KeyRound, Plus, Terminal, Trash2, X } from 'lucide-vue-next'
import { computed, ref, watch } from 'vue'
import { z } from 'zod'
import CodeEditor from '@/components/common/CodeEditor.vue'
import {
  createApiKey,
  createServerGroup,
  listApiKeys,
  regenerateApiKey,
  type ServerGroup,
} from '@/services/admin.service'

interface Props {
  open: boolean
  groups: ServerGroup[]
}

interface ClientRow {
  groupId: string
  name: string
  target: string
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
  groupCreated: []
}>()

const queryCache = useQueryCache()

const { data: apiKeys } = useQuery({
  key: () => ['app-api-keys'],
  query: () => listApiKeys(),
})

const rows = ref<ClientRow[]>([])
const selectedKeyId = ref('')
const plainKeyMap = ref<Record<string, string>>({})
const activeTab = ref<'install' | 'docker' | 'compose'>('install')
const generated = ref(false)
const errorMsg = ref('')

// Quick "Add API Key" inline modal
const quickKeyModalOpen = ref(false)
const quickKeyName = ref('')
const quickKeySaving = ref(false)
const quickKeyError = ref('')

// Quick "Add Group" inline modal
const quickGroupModalOpen = ref(false)
const quickGroupRowIdx = ref(0)
const quickGroupName = ref('')
const quickGroupSaving = ref(false)
const quickGroupError = ref('')

function openQuickGroupModal(idx: number) {
  quickGroupRowIdx.value = idx
  quickGroupName.value = ''
  quickGroupError.value = ''
  quickGroupModalOpen.value = true
}

async function handleCreateQuickGroup() {
  quickGroupError.value = ''
  const name = quickGroupName.value.trim()
  if (name.length < 2) {
    quickGroupError.value = 'Group name must be at least 2 characters'
    return
  }
  quickGroupSaving.value = true
  try {
    const created = await createServerGroup(name)
    await queryCache.invalidateQueries({ key: ['app-admin-groups'] })
    emit('groupCreated')
    if (rows.value[quickGroupRowIdx.value]) {
      rows.value[quickGroupRowIdx.value]!.groupId = created.id
    }
    quickGroupModalOpen.value = false
  } catch {
    quickGroupError.value = 'Failed to create group.'
  } finally {
    quickGroupSaving.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    errorMsg.value = ''
    generated.value = false
    const defaultGroup = props.groups[0]?.id ?? ''
    if (rows.value.length === 0) {
      rows.value = [{ groupId: defaultGroup, name: '', target: '' }]
    }
    if (!selectedKeyId.value && apiKeys.value && apiKeys.value.length > 0) {
      selectedKeyId.value = apiKeys.value[0]!.id
    }
  },
)

function addRow() {
  rows.value.push({
    groupId: props.groups[0]?.id ?? '',
    name: '',
    target: '',
  })
}

function removeRow(idx: number) {
  if (rows.value.length <= 1) return
  rows.value.splice(idx, 1)
}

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
    await queryCache.invalidateQueries({ key: ['app-api-keys'] })
  } catch {
    quickKeyError.value = 'Failed to create API key.'
  } finally {
    quickKeySaving.value = false
  }
}

const serverOrigin = computed(() =>
  typeof window !== 'undefined' ? window.location.origin : 'https://status.example.com',
)

const selectedApiKeyToken = computed(() => {
  if (selectedKeyId.value && plainKeyMap.value[selectedKeyId.value]) {
    return plainKeyMap.value[selectedKeyId.value]!
  }
  const found = apiKeys.value?.find((k) => k.id === selectedKeyId.value)
  if (found?.key_value) {
    return found.key_value
  }
  return found ? `${found.key_prefix}***_REPLACE_WITH_FULL_KEY` : '<YOUR_API_KEY>'
})

const formatString = computed(() =>
  rows.value
    .map((r) => `${r.groupId.trim()}///${r.target.trim()}///${r.name.trim()}`)
    .join('|||'),
)

const installScriptSnippet = computed(
  () => `curl -fsSL https://raw.githubusercontent.com/swcs-lab/lifetime/main/install-client.sh | bash -s -- \\
  --server "${serverOrigin.value}" \\
  --key "${selectedApiKeyToken.value}" \\
  --format "${formatString.value}"`,
)

const dockerCliSnippet = computed(
  () => `docker run -d \\
  --name lifetime-client \\
  --restart unless-stopped \\
  --network host \\
  -e LIFETIME_SERVER_URL="${serverOrigin.value}" \\
  -e LIFETIME_API_KEY="${selectedApiKeyToken.value}" \\
  -e LIFETIME_CLIENT_FORMAT="${formatString.value}" \\
  swcslab/lifetime-client:latest`,
)

const dockerComposeSnippet = computed(
  () => `services:
  lifetime-client:
    image: swcslab/lifetime-client:latest
    container_name: lifetime-client
    restart: unless-stopped
    network_mode: host
    environment:
      LIFETIME_SERVER_URL: "${serverOrigin.value}"
      LIFETIME_API_KEY: "${selectedApiKeyToken.value}"
      LIFETIME_CLIENT_FORMAT: "${formatString.value}"`,
)

const activeSnippet = computed(() => {
  if (activeTab.value === 'docker') return dockerCliSnippet.value
  if (activeTab.value === 'compose') return dockerComposeSnippet.value
  return installScriptSnippet.value
})

const activeLanguage = computed<'shell' | 'yaml'>(() =>
  activeTab.value === 'compose' ? 'yaml' : 'shell',
)

const rowSchema = z.object({
  groupId: z.string().min(1, 'Please select a group for each row'),
  name: z.string().min(2, 'Server name must be at least 2 characters'),
  target: z.string().url('Each target must be a valid URL (e.g. http://127.0.0.1:8080/health)'),
})

async function handleGenerate() {
  errorMsg.value = ''
  if (!selectedKeyId.value) {
    errorMsg.value = 'Please select or create an API Key first.'
    return
  }
  for (let i = 0; i < rows.value.length; i++) {
    const parsed = rowSchema.safeParse(rows.value[i])
    if (!parsed.success) {
      errorMsg.value = `Row ${i + 1}: ${parsed.error.issues[0]?.message ?? 'Invalid target row'}`
      return
    }
  }

  const found = apiKeys.value?.find((k) => k.id === selectedKeyId.value)
  if (!plainKeyMap.value[selectedKeyId.value] && !found?.key_value) {
    try {
      const regen = await regenerateApiKey(selectedKeyId.value)
      plainKeyMap.value[regen.api_key.id] = regen.plain_key
      await queryCache.invalidateQueries({ key: ['app-api-keys'] })
    } catch {
      errorMsg.value = 'Failed to resolve API Key token.'
      return
    }
  }

  generated.value = true
}
</script>

<template>
  <div v-if="open" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
    <div
      class="w-full max-w-3xl max-h-[90vh] flex flex-col rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] shadow-2xl overflow-hidden"
    >
      <div
        class="px-5 py-4 border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between shrink-0"
      >
        <div class="flex items-center gap-2">
          <Terminal class="w-4 h-4 text-[#10b981]" />
          <h2 class="text-[17px] font-bold text-[#131a26] dark:text-white">
            Add Client (WebSocket Agent)
          </h2>
        </div>
        <button
          type="button"
          class="p-1 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
          @click="emit('close')"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <div class="p-5 space-y-5 overflow-y-auto flex-1">
        <!-- Target Table -->
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <label class="text-[12px] font-medium text-[#131a26] dark:text-white">
              Local Targets to Monitor <span class="text-[#df484a]">*</span>
            </label>
            <button
              type="button"
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-[#10b981]/10 text-[#059669] dark:text-[#34d399] hover:bg-[#10b981]/20 text-[12px] font-medium cursor-pointer"
              @click="addRow"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>Add Row</span>
            </button>
          </div>

          <div
            class="rounded-lg border border-[#e5e5e5] dark:border-[#243044] overflow-x-auto"
          >
            <table class="w-full text-left border-collapse text-[13px]">
              <thead>
                <tr
                  class="border-b border-[#e5e5e5] dark:border-[#243044] bg-[#f8f9fb] dark:bg-[#0b0f17]/60 text-[#687790] dark:text-[#94a3b8] text-[11px] uppercase"
                >
                  <th class="py-2 px-3 font-medium">Group <span class="text-[#df484a]">*</span></th>
                  <th class="py-2 px-3 font-medium">Name <span class="text-[#df484a]">*</span></th>
                  <th class="py-2 px-3 font-medium">Target URL <span class="text-[#df484a]">*</span></th>
                  <th class="py-2 px-2 w-10" />
                </tr>
              </thead>
              <tbody class="divide-y divide-[#e5e5e5] dark:divide-[#243044]">
                <tr v-for="(row, idx) in rows" :key="idx">
                  <td class="p-2 min-w-[190px]">
                    <div class="flex items-center gap-1.5">
                      <div class="relative flex-1 min-w-0">
                        <select
                          v-model="row.groupId"
                          class="appearance-none w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] pl-2.5 pr-7 py-1.5 text-[12px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none cursor-pointer"
                        >
                          <option value="" disabled>Select group</option>
                          <option v-for="g in groups" :key="g.id" :value="g.id">
                            {{ g.name }}
                          </option>
                        </select>
                        <ChevronDown
                          class="w-3.5 h-3.5 text-[#687790] pointer-events-none absolute right-2 top-1/2 -translate-y-1/2"
                        />
                      </div>
                      <button
                        type="button"
                        title="Add Group"
                        class="p-1.5 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-[#f8f9fb] dark:bg-[#0b0f17] hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] text-[#10b981] shrink-0 cursor-pointer"
                        @click="openQuickGroupModal(idx)"
                      >
                        <FolderPlus class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </td>
                  <td class="p-2 min-w-[150px]">
                    <input
                      v-model="row.name"
                      type="text"
                      placeholder="e.g. Local Postgres API"
                      class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-2.5 py-1.5 text-[12px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
                    />
                  </td>
                  <td class="p-2 min-w-[220px]">
                    <input
                      v-model="row.target"
                      type="url"
                      placeholder="http://127.0.0.1:8080/health"
                      class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-2.5 py-1.5 text-[12px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
                    />
                  </td>
                  <td class="p-2 text-center">
                    <button
                      type="button"
                      :disabled="rows.length <= 1"
                      title="Remove row"
                      class="p-1.5 rounded-lg text-[#df484a] hover:bg-[#df484a]/10 disabled:opacity-30 cursor-pointer"
                      @click="removeRow(idx)"
                    >
                      <Trash2 class="w-4 h-4" />
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- API Key Selector + Inline Quick Add -->
        <div>
          <label class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1.5">
            API Key <span class="text-[#df484a]">*</span>
          </label>
          <div class="flex flex-wrap items-center gap-2">
            <div class="relative flex-1 min-w-[220px]">
              <select
                v-model="selectedKeyId"
                class="appearance-none w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] pl-3 pr-9 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none cursor-pointer"
              >
                <option value="" disabled>Select an API Key</option>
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
              class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-[#f8f9fb] dark:bg-[#0b0f17] hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] text-[12px] font-medium text-[#131a26] dark:text-white cursor-pointer"
              @click="openQuickKeyModal"
            >
              <KeyRound class="w-3.5 h-3.5 text-[#10b981]" />
              <span>Add API Key</span>
            </button>
          </div>
          <p
            v-if="selectedKeyId && !plainKeyMap[selectedKeyId]"
            class="mt-1 text-[11px] text-[#f59e0b]"
          >
            Existing key selected: replace <code>&lt;key_prefix&gt;***_REPLACE_WITH_FULL_KEY</code> with
            your saved token, or click <strong>Add API Key</strong> to generate a ready-to-run token.
          </p>
        </div>

        <div
          v-if="errorMsg"
          class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[12px] text-[#df484a]"
        >
          {{ errorMsg }}
        </div>

        <div class="flex justify-end">
          <button
            type="button"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] text-white text-[13px] font-medium cursor-pointer"
            @click="handleGenerate"
          >
            <Terminal class="w-4 h-4" />
            <span>Generate Client Commands</span>
          </button>
        </div>

        <!-- Generated Output (CodeMirror) -->
        <div
          v-if="generated"
          class="pt-4 border-t border-[#e5e5e5] dark:border-[#243044] space-y-3"
        >
          <div class="flex flex-wrap items-center gap-1.5 text-[12px]">
            <button
              v-for="tab in ([
                { id: 'install', label: 'Install Script (install-client.sh)' },
                { id: 'docker', label: 'Docker CLI' },
                { id: 'compose', label: 'Docker Compose' },
              ] as const)"
              :key="tab.id"
              type="button"
              class="px-3 py-1.5 rounded-lg font-medium border cursor-pointer transition-colors"
              :class="
                activeTab === tab.id
                  ? 'bg-[#131a26] dark:bg-[#10b981] text-white border-[#131a26] dark:border-[#10b981]'
                  : 'bg-white dark:bg-[#0b0f17] text-[#687790] dark:text-[#94a3b8] border-[#e5e5e5] dark:border-[#243044]'
              "
              @click="activeTab = tab.id"
            >
              {{ tab.label }}
            </button>
          </div>

          <CodeEditor :model-value="activeSnippet" :language="activeLanguage" max-height="260px" />
        </div>
      </div>
    </div>

    <!-- Quick Add Group Sub-Modal -->
    <div
      v-if="quickGroupModalOpen"
      class="fixed inset-0 z-[60] flex items-center justify-center bg-black/55 p-4"
    >
      <div
        class="w-full max-w-sm rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] shadow-xl overflow-hidden"
      >
        <div
          class="px-5 py-4 border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between"
        >
          <h3 class="text-[15px] font-bold text-[#131a26] dark:text-white">Quick Add Group</h3>
          <button
            type="button"
            class="p-1 rounded-lg text-[#687790] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
            @click="quickGroupModalOpen = false"
          >
            <X class="w-4 h-4" />
          </button>
        </div>

        <form class="p-5 space-y-4" @submit.prevent="handleCreateQuickGroup">
          <div>
            <label
              for="quick-group-name"
              class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1"
            >
              Group Name <span class="text-[#df484a]">*</span>
            </label>
            <input
              id="quick-group-name"
              v-model="quickGroupName"
              type="text"
              placeholder="e.g. Internal Services"
              class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
            />
          </div>

          <div
            v-if="quickGroupError"
            class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[12px] text-[#df484a]"
          >
            {{ quickGroupError }}
          </div>

          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] cursor-pointer"
              @click="quickGroupModalOpen = false"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="quickGroupSaving"
              class="px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white text-[13px] font-medium cursor-pointer"
            >
              {{ quickGroupSaving ? 'Saving...' : 'Create & Select' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Quick Add API Key Sub-Modal -->
    <div
      v-if="quickKeyModalOpen"
      class="fixed inset-0 z-[60] flex items-center justify-center bg-black/55 p-4"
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
              for="quick-key-name"
              class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1"
            >
              Key Name <span class="text-[#df484a]">*</span>
            </label>
            <input
              id="quick-key-name"
              v-model="quickKeyName"
              type="text"
              placeholder="e.g. Internal Worker 01"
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
  </div>
</template>
