<script setup lang="ts">
defineOptions({ name: 'AppServersPage' })
import { useQuery } from '@pinia/colada'
import { Pause, Pencil, Play, Plus, Trash2 } from 'lucide-vue-next'
import { ref } from 'vue'
import {
  createAdminMonitor,
  deleteAdminMonitor,
  listAdminMonitors,
  toggleAdminMonitor,
  updateAdminMonitor,
  type AdminMonitor,
  type MonitorPayload,
} from '@/services/admin.service'
import ServerModal from '@/views/app/servers/ServerModal.vue'

const { data: servers, isPending, refetch } = useQuery({
  key: () => ['app-admin-servers'],
  query: () => listAdminMonitors(),
})

const modalOpen = ref(false)
const editingServer = ref<AdminMonitor | null>(null)
const saving = ref(false)
const deletingTarget = ref<AdminMonitor | null>(null)

function openAdd() {
  editingServer.value = null
  modalOpen.value = true
}

function openEdit(item: AdminMonitor) {
  editingServer.value = item
  modalOpen.value = true
}

async function handleSave(payload: MonitorPayload) {
  saving.value = true
  try {
    if (editingServer.value) {
      await updateAdminMonitor(editingServer.value.id, payload)
    } else {
      await createAdminMonitor(payload)
    }
    modalOpen.value = false
    await refetch()
  } finally {
    saving.value = false
  }
}

async function handleToggle(item: AdminMonitor) {
  await toggleAdminMonitor(item.id)
  await refetch()
}

async function confirmDelete() {
  if (!deletingTarget.value) return
  await deleteAdminMonitor(deletingTarget.value.id)
  deletingTarget.value = null
  await refetch()
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-[22px] font-bold text-[#131a26]">Servers</h1>
        <p class="text-[13px] text-[#687790]">Add, pause, edit, or remove monitored endpoints.</p>
      </div>

      <button
        type="button"
        class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] text-white text-[13px] font-medium cursor-pointer"
        @click="openAdd"
      >
        <Plus class="w-4 h-4" />
        <span>Add Server</span>
      </button>
    </div>

    <div class="status-card overflow-x-auto">
      <div v-if="isPending" class="p-8 text-center text-[#687790] text-[14px]">
        Loading servers...
      </div>

      <table v-else class="w-full text-left border-collapse text-[13px]">
        <thead>
          <tr class="border-b border-[#e5e5e5] text-[#687790] text-[12px] uppercase">
            <th class="py-3 px-4 font-medium">Server</th>
            <th class="py-3 px-4 font-medium">Type</th>
            <th class="py-3 px-4 font-medium hidden md:table-cell">Target</th>
            <th class="py-3 px-4 font-medium">Status</th>
            <th class="py-3 px-4 font-medium hidden sm:table-cell">Latency</th>
            <th class="py-3 px-4 font-medium text-right">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[#e5e5e5]">
          <tr v-for="s in servers" :key="s.id" class="hover:bg-[#f8f9fb]">
            <td class="py-3 px-4 font-semibold text-[#131a26]">
              <div>{{ s.name }}</div>
              <div class="text-[11px] font-normal text-[#687790] md:hidden truncate max-w-[180px]">
                {{ s.target }}
              </div>
            </td>
            <td class="py-3 px-4 uppercase text-[11px] font-bold text-[#687790]">{{ s.type }}</td>
            <td class="py-3 px-4 text-[#687790] hidden md:table-cell max-w-[240px] truncate">
              {{ s.target }}
            </td>
            <td class="py-3 px-4">
              <span
                class="px-2 py-0.5 rounded text-[11px] font-bold uppercase"
                :class="
                  s.status === 'down'
                    ? 'bg-[#df484a]/10 text-[#df484a]'
                    : s.status === 'paused'
                      ? 'bg-[#f1f4f8] text-[#687790]'
                      : 'bg-[#3bd671]/15 text-[#26b859]'
                "
              >
                {{ s.status }}
              </span>
            </td>
            <td class="py-3 px-4 text-[#687790] hidden sm:table-cell">
              {{ s.last_response_time_ms }} ms
            </td>
            <td class="py-3 px-4 text-right">
              <div class="inline-flex items-center gap-1">
                <button
                  type="button"
                  :title="s.status === 'paused' ? 'Resume' : 'Pause'"
                  class="p-1.5 rounded-lg text-[#687790] hover:text-[#131a26] hover:bg-[#f1f4f8] cursor-pointer"
                  @click="handleToggle(s)"
                >
                  <Play v-if="s.status === 'paused'" class="w-4 h-4 text-[#10b981]" />
                  <Pause v-else class="w-4 h-4" />
                </button>
                <button
                  type="button"
                  title="Edit"
                  class="p-1.5 rounded-lg text-[#687790] hover:text-[#131a26] hover:bg-[#f1f4f8] cursor-pointer"
                  @click="openEdit(s)"
                >
                  <Pencil class="w-4 h-4" />
                </button>
                <button
                  type="button"
                  title="Delete"
                  class="p-1.5 rounded-lg text-[#df484a] hover:bg-[#df484a]/10 cursor-pointer"
                  @click="deletingTarget = s"
                >
                  <Trash2 class="w-4 h-4" />
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="!servers || servers.length === 0">
            <td colspan="6" class="py-8 text-center text-[#687790]">No servers configured yet.</td>
          </tr>
        </tbody>
      </table>
    </div>

    <ServerModal
      :open="modalOpen"
      :editing="editingServer"
      :saving="saving"
      @close="modalOpen = false"
      @save="handleSave"
    />

    <!-- Custom Delete Confirmation Modal (No native window.confirm) -->
    <div
      v-if="deletingTarget"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
      @click.self="deletingTarget = null"
    >
      <div class="w-full max-w-sm rounded-xl bg-white border border-[#e5e5e5] p-5 shadow-xl">
        <h3 class="text-[16px] font-bold text-[#131a26]">Delete Server?</h3>
        <p class="mt-1.5 text-[13px] text-[#687790]">
          Remove <strong class="text-[#131a26]">{{ deletingTarget.name }}</strong> and all its check
          history? This action cannot be undone.
        </p>
        <div class="mt-4 flex justify-end gap-2">
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] text-[13px] text-[#687790] cursor-pointer"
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
