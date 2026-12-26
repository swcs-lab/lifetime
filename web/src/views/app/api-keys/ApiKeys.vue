<script setup lang="ts">
defineOptions({ name: 'AppApiKeysPage' })
import { useQuery, useQueryCache } from '@pinia/colada'
import { Check, Copy, KeyRound, Plus, RefreshCw, Trash2, X } from 'lucide-vue-next'
import { ref } from 'vue'
import {
  createApiKey,
  deleteApiKey,
  listApiKeys,
  regenerateApiKey,
  type ApiKeyItem,
} from '@/services/admin.service'

const queryCache = useQueryCache()

const { data: keys, isPending } = useQuery({
  key: () => ['app-api-keys'],
  query: () => listApiKeys(),
})

const modalOpen = ref(false)
const keyName = ref('')
const saving = ref(false)
const errorMsg = ref('')

const createdPlainKey = ref('')
const copied = ref(false)
const deletingKey = ref<ApiKeyItem | null>(null)

function openCreate() {
  keyName.value = ''
  errorMsg.value = ''
  modalOpen.value = true
}

async function handleCreate() {
  errorMsg.value = ''
  const name = keyName.value.trim()
  if (name.length < 2) {
    errorMsg.value = 'API Key name must be at least 2 characters'
    return
  }
  saving.value = true
  try {
    const res = await createApiKey(name)
    createdPlainKey.value = res.plain_key
    modalOpen.value = false
    await queryCache.invalidateQueries({ key: ['app-api-keys'] })
  } catch {
    errorMsg.value = 'Failed to create API key.'
  } finally {
    saving.value = false
  }
}

async function confirmDelete() {
  if (!deletingKey.value) return
  await deleteApiKey(deletingKey.value.id)
  deletingKey.value = null
  await queryCache.invalidateQueries({ key: ['app-api-keys'] })
}

async function handleRegenerate(k: ApiKeyItem) {
  const res = await regenerateApiKey(k.id)
  createdPlainKey.value = res.plain_key
  await queryCache.invalidateQueries({ key: ['app-api-keys'] })
}

async function copyCreatedKey() {
  if (!createdPlainKey.value) return
  await navigator.clipboard.writeText(createdPlainKey.value)
  copied.value = true
  window.setTimeout(() => {
    copied.value = false
  }, 1800)
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-[22px] font-bold text-[#131a26] dark:text-white">API Keys</h1>
        <p class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
          Manage API keys for `lifetime-client` SSE agents and `/integration` API queries.
        </p>
      </div>

      <button
        type="button"
        class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] text-white text-[13px] font-medium cursor-pointer"
        @click="openCreate"
      >
        <Plus class="w-4 h-4" />
        <span>Create API Key</span>
      </button>
    </div>

    <!-- One-time plain key banner -->
    <div
      v-if="createdPlainKey"
      class="status-card p-4 border-[#10b981]/40 bg-[#10b981]/5 space-y-2"
    >
      <div class="flex items-center justify-between gap-2">
        <span class="text-[13px] font-bold text-[#059669] dark:text-[#34d399]">
          New API Key Created — copy it now (shown only once):
        </span>
        <button
          type="button"
          class="text-[#687790] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
          @click="createdPlainKey = ''"
        >
          <X class="w-4 h-4" />
        </button>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <code
          class="flex-1 min-w-0 px-3 py-2 rounded-lg bg-white dark:bg-[#0b0f17] border border-[#e5e5e5] dark:border-[#243044] font-mono text-[12px] text-[#131a26] dark:text-white break-all"
        >
          {{ createdPlainKey }}
        </code>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg bg-[#131a26] dark:bg-[#10b981] text-white text-[12px] font-medium cursor-pointer"
          @click="copyCreatedKey"
        >
          <Check v-if="copied" class="w-3.5 h-3.5" />
          <Copy v-else class="w-3.5 h-3.5" />
          <span>{{ copied ? 'Copied' : 'Copy' }}</span>
        </button>
      </div>
    </div>

    <!-- Table -->
    <div class="status-card overflow-x-auto">
      <div v-if="isPending" class="p-8 text-center text-[#687790] dark:text-[#94a3b8] text-[14px]">
        Loading API keys...
      </div>

      <div
        v-else-if="!keys || keys.length === 0"
        class="p-8 text-center text-[#687790] dark:text-[#94a3b8] text-[14px]"
      >
        No API keys yet. Click <strong class="text-[#131a26] dark:text-white">Create API Key</strong> to
        generate one.
      </div>

      <table v-else class="w-full text-left border-collapse text-[13px]">
        <thead>
          <tr
            class="border-b border-[#e5e5e5] dark:border-[#243044] bg-[#f8f9fb] dark:bg-[#0b0f17]/60 text-[#687790] dark:text-[#94a3b8] text-[12px] uppercase"
          >
            <th class="py-3 px-4 font-medium">Name</th>
            <th class="py-3 px-4 font-medium">Key Prefix</th>
            <th class="py-3 px-4 font-medium hidden sm:table-cell">Last Used</th>
            <th class="py-3 px-4 font-medium hidden md:table-cell">Created</th>
            <th class="py-3 px-4 font-medium text-right">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[#e5e5e5] dark:divide-[#243044]">
          <tr
            v-for="k in keys"
            :key="k.id"
            class="hover:bg-[#f8f9fb] dark:hover:bg-[#1e293b]/50"
          >
            <td class="py-3 px-4 font-semibold text-[#131a26] dark:text-white">
              <div class="flex items-center gap-2">
                <KeyRound class="w-4 h-4 text-[#10b981]" />
                <span>{{ k.name }}</span>
              </div>
            </td>
            <td class="py-3 px-4 font-mono text-[12px] text-[#687790] dark:text-[#94a3b8]">
              {{ k.key_prefix }}...
            </td>
            <td class="py-3 px-4 text-[#687790] dark:text-[#94a3b8] hidden sm:table-cell">
              {{ k.last_used_at ? new Date(k.last_used_at).toLocaleString() : 'Never' }}
            </td>
            <td class="py-3 px-4 text-[#687790] dark:text-[#94a3b8] hidden md:table-cell">
              {{ new Date(k.created_at).toLocaleDateString() }}
            </td>
            <td class="py-3 px-4 text-right">
              <div class="inline-flex items-center gap-1">
                <button
                  type="button"
                  title="Regenerate API Key"
                  class="p-1.5 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#10b981] hover:bg-[#10b981]/10 cursor-pointer"
                  @click="handleRegenerate(k)"
                >
                  <RefreshCw class="w-4 h-4" />
                </button>
                <button
                  type="button"
                  title="Delete API Key"
                  class="p-1.5 rounded-lg text-[#df484a] hover:bg-[#df484a]/10 cursor-pointer"
                  @click="deletingKey = k"
                >
                  <Trash2 class="w-4 h-4" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Create Modal -->
    <div
      v-if="modalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
    >
      <div
        class="w-full max-w-sm rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] shadow-xl overflow-hidden"
      >
        <div
          class="px-5 py-4 border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between"
        >
          <h2 class="text-[16px] font-bold text-[#131a26] dark:text-white">Create API Key</h2>
          <button
            type="button"
            class="p-1 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
            @click="modalOpen = false"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <form class="p-5 space-y-4" @submit.prevent="handleCreate">
          <div>
            <label
              for="api-key-name"
              class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1"
            >
              Key Name <span class="text-[#df484a]">*</span>
            </label>
            <input
              id="api-key-name"
              v-model="keyName"
              type="text"
              placeholder="e.g. Production VPC Client"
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
            class="flex justify-end gap-2 pt-2 border-t border-[#e5e5e5] dark:border-[#243044]"
          >
            <button
              type="button"
              class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] cursor-pointer"
              @click="modalOpen = false"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="saving"
              class="px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white text-[13px] font-medium cursor-pointer"
            >
              {{ saving ? 'Creating...' : 'Create Key' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Delete Confirmation -->
    <div
      v-if="deletingKey"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
    >
      <div
        class="w-full max-w-sm rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] p-5 shadow-xl"
      >
        <h3 class="text-[16px] font-bold text-[#131a26] dark:text-white">Delete API Key?</h3>
        <p class="mt-1.5 text-[13px] text-[#687790] dark:text-[#94a3b8]">
          Revoke <strong class="text-[#131a26] dark:text-white">{{ deletingKey.name }}</strong>?
          Connected clients using this key will lose SSE access.
        </p>
        <div class="mt-4 flex justify-end gap-2">
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] cursor-pointer"
            @click="deletingKey = null"
          >
            Cancel
          </button>
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg bg-[#df484a] hover:bg-[#d02427] text-white text-[13px] font-medium cursor-pointer"
            @click="confirmDelete"
          >
            Delete
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
