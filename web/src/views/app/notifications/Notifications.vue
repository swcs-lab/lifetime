<script setup lang="ts">
defineOptions({ name: 'AppNotificationsPage' })
import { useQuery } from '@pinia/colada'
import { Bell, Pencil, Plus, Send, Trash2 } from 'lucide-vue-next'
import { ref } from 'vue'
import {
  createNotification,
  deleteNotification,
  listNotifications,
  testNotification,
  toggleNotification,
  updateNotification,
  type NotificationChannel,
  type NotificationPayload,
} from '@/services/admin.service'
import NotificationModal from '@/views/app/notifications/NotificationModal.vue'

const { data: channels, isPending, refetch } = useQuery({
  key: () => ['app-admin-notifications'],
  query: () => listNotifications(),
})

const modalOpen = ref(false)
const editing = ref<NotificationChannel | null>(null)
const saving = ref(false)
const deletingTarget = ref<NotificationChannel | null>(null)
const feedbackMsg = ref('')
const feedbackError = ref('')

function openAdd() {
  editing.value = null
  modalOpen.value = true
}

function openEdit(ch: NotificationChannel) {
  editing.value = ch
  modalOpen.value = true
}

async function handleSave(payload: NotificationPayload) {
  saving.value = true
  try {
    if (editing.value) {
      await updateNotification(editing.value.id, payload)
    } else {
      await createNotification(payload)
    }
    modalOpen.value = false
    await refetch()
  } finally {
    saving.value = false
  }
}

async function handleToggle(ch: NotificationChannel) {
  await toggleNotification(ch.id)
  await refetch()
}

async function handleTest(ch: NotificationChannel) {
  feedbackMsg.value = ''
  feedbackError.value = ''
  try {
    await testNotification(ch.id)
    feedbackMsg.value = `Test alert sent to "${ch.name}".`
  } catch {
    feedbackError.value = `Failed to send test alert to "${ch.name}". Check credentials or URL.`
  }
}

async function confirmDelete() {
  if (!deletingTarget.value) return
  await deleteNotification(deletingTarget.value.id)
  deletingTarget.value = null
  await refetch()
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-[22px] font-bold text-[#131a26] dark:text-white">Notifications</h1>
        <p class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
          Integrate Discord bots, Telegram bots, and custom webhooks for instant incident alerts.
        </p>
      </div>

      <button
        type="button"
        class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] text-white text-[13px] font-medium cursor-pointer"
        @click="openAdd"
      >
        <Plus class="w-4 h-4" />
        <span>Add Channel</span>
      </button>
    </div>

    <div
      v-if="feedbackMsg"
      class="rounded-lg bg-[#3bd671]/15 border border-[#3bd671]/30 px-4 py-2.5 text-[13px] text-[#059669] dark:text-[#34d399]"
    >
      {{ feedbackMsg }}
    </div>
    <div
      v-if="feedbackError"
      class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-4 py-2.5 text-[13px] text-[#df484a]"
    >
      {{ feedbackError }}
    </div>

    <div class="status-card overflow-x-auto">
      <div v-if="isPending" class="p-8 text-center text-[#687790] dark:text-[#94a3b8] text-[14px]">
        Loading channels...
      </div>

      <div
        v-else-if="!channels || channels.length === 0"
        class="p-8 text-center text-[#687790] dark:text-[#94a3b8] text-[14px]"
      >
        No notification channels configured yet. Add Discord, Telegram, or Webhook to receive alerts.
      </div>

      <table v-else class="w-full text-left border-collapse text-[13px]">
        <thead>
          <tr
            class="border-b border-[#e5e5e5] dark:border-[#243044] text-[#687790] dark:text-[#94a3b8] text-[12px] uppercase"
          >
            <th class="py-3 px-4 font-medium">Name</th>
            <th class="py-3 px-4 font-medium">Provider</th>
            <th class="py-3 px-4 font-medium">Status</th>
            <th class="py-3 px-4 font-medium text-right">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[#e5e5e5] dark:divide-[#243044]">
          <tr
            v-for="ch in channels"
            :key="ch.id"
            class="hover:bg-[#f8f9fb] dark:hover:bg-[#1e293b]/50"
          >
            <td class="py-3 px-4 font-semibold text-[#131a26] dark:text-white">
              <div class="flex items-center gap-2">
                <Bell class="w-4 h-4 text-[#10b981]" />
                <span>{{ ch.name }}</span>
              </div>
            </td>
            <td class="py-3 px-4 uppercase text-[11px] font-bold text-[#687790] dark:text-[#94a3b8]">
              {{ ch.type }}
            </td>
            <td class="py-3 px-4">
              <button
                type="button"
                class="px-2.5 py-0.5 rounded text-[11px] font-bold uppercase cursor-pointer"
                :class="
                  ch.is_active
                    ? 'bg-[#3bd671]/15 text-[#26b859]'
                    : 'bg-[#f1f4f8] dark:bg-[#1e293b] text-[#687790] dark:text-[#94a3b8]'
                "
                @click="handleToggle(ch)"
              >
                {{ ch.is_active ? 'Active' : 'Disabled' }}
              </button>
            </td>
            <td class="py-3 px-4 text-right">
              <div class="inline-flex items-center gap-1">
                <button
                  type="button"
                  title="Send Test Alert"
                  class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-[#f1f4f8] dark:bg-[#1e293b] hover:bg-[#e5e5e5] dark:hover:bg-[#334155] text-[#131a26] dark:text-white text-[12px] font-medium cursor-pointer"
                  @click="handleTest(ch)"
                >
                  <Send class="w-3.5 h-3.5" />
                  <span class="hidden sm:inline">Test</span>
                </button>
                <button
                  type="button"
                  title="Edit"
                  class="p-1.5 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] cursor-pointer"
                  @click="openEdit(ch)"
                >
                  <Pencil class="w-4 h-4" />
                </button>
                <button
                  type="button"
                  title="Delete"
                  class="p-1.5 rounded-lg text-[#df484a] hover:bg-[#df484a]/10 cursor-pointer"
                  @click="deletingTarget = ch"
                >
                  <Trash2 class="w-4 h-4" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <NotificationModal
      :open="modalOpen"
      :editing="editing"
      :saving="saving"
      @close="modalOpen = false"
      @save="handleSave"
    />

    <div
      v-if="deletingTarget"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
    >
      <div
        class="w-full max-w-sm rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] p-5 shadow-xl"
      >
        <h3 class="text-[16px] font-bold text-[#131a26] dark:text-white">
          Delete Notification Channel?
        </h3>
        <p class="mt-1.5 text-[13px] text-[#687790] dark:text-[#94a3b8]">
          Remove <strong class="text-[#131a26] dark:text-white">{{ deletingTarget.name }}</strong>?
        </p>
        <div class="mt-4 flex justify-end gap-2">
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
            @click="deletingTarget = null"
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
