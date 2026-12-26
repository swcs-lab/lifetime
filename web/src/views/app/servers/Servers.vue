<script setup lang="ts">
defineOptions({ name: 'AppServersPage' })
import { useQuery } from '@pinia/colada'
import {
  ChevronDown,
  FolderPlus,
  Pause,
  Pencil,
  Play,
  Plus,
  Terminal,
  Trash2,
  X,
} from 'lucide-vue-next'
import { ref } from 'vue'
import { z } from 'zod'
import {
  createAdminMonitor,
  createServerGroup,
  deleteAdminMonitor,
  deleteServerGroup,
  listServerGroups,
  toggleAdminMonitor,
  updateAdminMonitor,
  updateServerGroup,
  type AdminMonitor,
  type MonitorPayload,
  type ServerGroup,
} from '@/services/admin.service'
import AddClientModal from '@/views/app/servers/AddClientModal.vue'
import ServerModal from '@/views/app/servers/ServerModal.vue'

const { data: groups, isPending, refetch } = useQuery({
  key: () => ['app-admin-groups'],
  query: () => listServerGroups(),
})

const openGroupIds = ref<Set<string>>(new Set())
const clientModalOpen = ref(false)

function toggleAccordion(id: string) {
  const next = new Set(openGroupIds.value)
  if (next.has(id)) {
    next.delete(id)
  } else {
    next.add(id)
  }
  openGroupIds.value = next
}

// Group Modal (1 field: Name)
const groupModalOpen = ref(false)
const editingGroup = ref<ServerGroup | null>(null)
const groupNameInput = ref('')
const groupError = ref('')
const groupSaving = ref(false)

const groupSchema = z.object({
  name: z.string().trim().min(2, 'Group name must be at least 2 characters').max(100),
})

function openAddGroup() {
  editingGroup.value = null
  groupNameInput.value = ''
  groupError.value = ''
  groupModalOpen.value = true
}

function openEditGroup(grp: ServerGroup) {
  editingGroup.value = grp
  groupNameInput.value = grp.name
  groupError.value = ''
  groupModalOpen.value = true
}

async function saveGroup() {
  groupError.value = ''
  const parsed = groupSchema.safeParse({ name: groupNameInput.value })
  if (!parsed.success) {
    groupError.value = parsed.error.issues[0]?.message ?? 'Invalid group name'
    return
  }
  groupSaving.value = true
  try {
    if (editingGroup.value) {
      await updateServerGroup(editingGroup.value.id, parsed.data.name)
    } else {
      const created = await createServerGroup(parsed.data.name)
      const next = new Set(openGroupIds.value)
      next.add(created.id)
      openGroupIds.value = next
    }
    groupModalOpen.value = false
    await refetch()
  } finally {
    groupSaving.value = false
  }
}

// Server Modal (2 fields: Name & URL)
const serverModalOpen = ref(false)
const activeGroupForServer = ref<ServerGroup | null>(null)
const editingServer = ref<AdminMonitor | null>(null)
const serverSaving = ref(false)

function openAddServer(grp: ServerGroup) {
  activeGroupForServer.value = grp
  editingServer.value = null
  serverModalOpen.value = true
}

function openEditServer(grp: ServerGroup, item: AdminMonitor) {
  activeGroupForServer.value = grp
  editingServer.value = item
  serverModalOpen.value = true
}

async function handleSaveServer(payload: MonitorPayload) {
  serverSaving.value = true
  try {
    if (editingServer.value) {
      await updateAdminMonitor(editingServer.value.id, payload)
    } else {
      await createAdminMonitor(payload)
    }
    serverModalOpen.value = false
    await refetch()
  } finally {
    serverSaving.value = false
  }
}

async function handleToggle(item: AdminMonitor) {
  await toggleAdminMonitor(item.id)
  await refetch()
}

// Delete Confirmations
const deletingGroup = ref<ServerGroup | null>(null)
const deletingServer = ref<AdminMonitor | null>(null)

async function confirmDeleteGroup() {
  if (!deletingGroup.value) return
  await deleteServerGroup(deletingGroup.value.id)
  deletingGroup.value = null
  await refetch()
}

async function confirmDeleteServer() {
  if (!deletingServer.value) return
  await deleteAdminMonitor(deletingServer.value.id)
  deletingServer.value = null
  await refetch()
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-[22px] font-bold text-[#131a26] dark:text-white">Servers</h1>
        <p class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
          Create server groups and manage monitored URLs inside each group.
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] hover:bg-[#f8f9fb] dark:hover:bg-[#1e293b] text-[#131a26] dark:text-white text-[13px] font-medium cursor-pointer"
          @click="clientModalOpen = true"
        >
          <Terminal class="w-4 h-4 text-[#10b981]" />
          <span>Add Client</span>
        </button>

        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] text-white text-[13px] font-medium cursor-pointer"
          @click="openAddGroup"
        >
          <FolderPlus class="w-4 h-4" />
          <span>Add Group</span>
        </button>
      </div>
    </div>

    <div
      v-if="isPending"
      class="status-card p-8 text-center text-[#687790] dark:text-[#94a3b8] text-[14px]"
    >
      Loading groups...
    </div>

    <div
      v-else-if="!groups || groups.length === 0"
      class="status-card p-8 text-center text-[#687790] dark:text-[#94a3b8] text-[14px]"
    >
      No server groups yet. Click
      <strong class="text-[#131a26] dark:text-white">Add Group</strong> to create your first group.
    </div>

    <!-- Accordion List of Groups -->
    <div v-else class="space-y-3">
      <div v-for="grp in groups" :key="grp.id" class="status-card overflow-hidden">
        <!-- Accordion Header -->
        <div
          class="px-5 py-4 flex flex-wrap items-center justify-between gap-3 bg-white dark:bg-[#131a26] hover:bg-[#f8f9fb] dark:hover:bg-[#1e293b]/70 transition-colors"
        >
          <button
            type="button"
            class="flex items-center gap-3 text-left flex-1 min-w-0 cursor-pointer"
            @click="toggleAccordion(grp.id)"
          >
            <ChevronDown
              class="w-4 h-4 text-[#687790] dark:text-[#94a3b8] transition-transform duration-200 shrink-0"
              :class="openGroupIds.has(grp.id) ? 'rotate-180' : ''"
            />
            <span class="font-bold text-[15px] text-[#131a26] dark:text-white truncate">
              {{ grp.name }}
            </span>
            <span
              class="px-2 py-0.5 rounded-full bg-[#f1f4f8] dark:bg-[#1e293b] text-[#687790] dark:text-[#94a3b8] text-[11px] font-semibold"
            >
              {{ grp.monitors.length }} server{{ grp.monitors.length === 1 ? '' : 's' }}
            </span>
          </button>

          <div class="flex items-center gap-1.5">
            <button
              type="button"
              class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-[#10b981]/10 text-[#059669] dark:text-[#34d399] hover:bg-[#10b981]/20 text-[12px] font-medium cursor-pointer"
              @click="openAddServer(grp)"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>Add Server</span>
            </button>
            <button
              type="button"
              title="Rename Group"
              class="p-1.5 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] cursor-pointer"
              @click="openEditGroup(grp)"
            >
              <Pencil class="w-4 h-4" />
            </button>
            <button
              type="button"
              title="Delete Group"
              class="p-1.5 rounded-lg text-[#df484a] hover:bg-[#df484a]/10 cursor-pointer"
              @click="deletingGroup = grp"
            >
              <Trash2 class="w-4 h-4" />
            </button>
          </div>
        </div>

        <!-- Accordion Body -->
        <div
          v-if="openGroupIds.has(grp.id)"
          class="border-t border-[#e5e5e5] dark:border-[#243044] overflow-x-auto"
        >
          <div
            v-if="grp.monitors.length === 0"
            class="p-6 text-center text-[13px] text-[#687790] dark:text-[#94a3b8] bg-[#fcfcfd] dark:bg-[#0b0f17]/40"
          >
            No servers in this group yet.
          </div>

          <table v-else class="w-full text-left border-collapse text-[13px]">
            <thead>
              <tr
                class="border-b border-[#e5e5e5] dark:border-[#243044] bg-[#f8f9fb] dark:bg-[#0b0f17]/60 text-[#687790] dark:text-[#94a3b8] text-[12px] uppercase"
              >
                <th class="py-2.5 px-4 font-medium">Server</th>
                <th class="py-2.5 px-4 font-medium hidden md:table-cell">URL</th>
                <th class="py-2.5 px-4 font-medium hidden sm:table-cell">Source</th>
                <th class="py-2.5 px-4 font-medium">Status</th>
                <th class="py-2.5 px-4 font-medium hidden sm:table-cell">Latency</th>
                <th class="py-2.5 px-4 font-medium text-right">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[#e5e5e5] dark:divide-[#243044]">
              <tr
                v-for="s in grp.monitors"
                :key="s.id"
                class="hover:bg-[#f8f9fb] dark:hover:bg-[#1e293b]/50"
              >
                <td class="py-3 px-4 font-semibold text-[#131a26] dark:text-white">
                  <div>{{ s.name }}</div>
                  <div
                    class="text-[11px] font-normal text-[#687790] dark:text-[#94a3b8] md:hidden truncate max-w-[200px]"
                  >
                    {{ s.target }}
                  </div>
                </td>
                <td
                  class="py-3 px-4 text-[#687790] dark:text-[#94a3b8] hidden md:table-cell max-w-[280px] truncate"
                >
                  {{ s.target }}
                </td>
                <td class="py-3 px-4 hidden sm:table-cell">
                  <span
                    class="px-2 py-0.5 rounded text-[11px] font-semibold uppercase"
                    :class="
                      s.source === 'client'
                        ? 'bg-[#3b82f6]/10 text-[#3b82f6]'
                        : 'bg-[#10b981]/10 text-[#10b981]'
                    "
                  >
                    {{ s.source }}
                  </span>
                </td>
                <td class="py-3 px-4">
                  <span
                    class="px-2 py-0.5 rounded text-[11px] font-bold uppercase"
                    :class="
                      s.status === 'down'
                        ? 'bg-[#df484a]/10 text-[#df484a]'
                        : s.status === 'paused'
                          ? 'bg-[#f1f4f8] dark:bg-[#1e293b] text-[#687790] dark:text-[#94a3b8]'
                          : 'bg-[#3bd671]/15 text-[#26b859]'
                    "
                  >
                    {{ s.status }}
                  </span>
                </td>
                <td class="py-3 px-4 text-[#687790] dark:text-[#94a3b8] hidden sm:table-cell">
                  {{ s.last_response_time_ms }} ms
                </td>
                <td class="py-3 px-4 text-right">
                  <div class="inline-flex items-center gap-1">
                    <button
                      type="button"
                      :title="s.status === 'paused' ? 'Resume' : 'Pause'"
                      class="p-1.5 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] cursor-pointer"
                      @click="handleToggle(s)"
                    >
                      <Play v-if="s.status === 'paused'" class="w-4 h-4 text-[#10b981]" />
                      <Pause v-else class="w-4 h-4" />
                    </button>
                    <button
                      type="button"
                      title="Edit"
                      class="p-1.5 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] cursor-pointer"
                      @click="openEditServer(grp, s)"
                    >
                      <Pencil class="w-4 h-4" />
                    </button>
                    <button
                      type="button"
                      title="Delete"
                      class="p-1.5 rounded-lg text-[#df484a] hover:bg-[#df484a]/10 cursor-pointer"
                      @click="deletingServer = s"
                    >
                      <Trash2 class="w-4 h-4" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Add/Edit Group Modal (1 Field: Name) -->
    <div
      v-if="groupModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
    >
      <div
        class="w-full max-w-sm rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] shadow-xl overflow-hidden"
      >
        <div
          class="px-5 py-4 border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between"
        >
          <h2 class="text-[16px] font-bold text-[#131a26] dark:text-white">
            {{ editingGroup ? 'Rename Group' : 'Add Group' }}
          </h2>
          <button
            type="button"
            class="p-1 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
            @click="groupModalOpen = false"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <form class="p-5 space-y-4" @submit.prevent="saveGroup">
          <div>
            <label
              for="group-name"
              class="block text-[12px] font-medium text-[#131a26] dark:text-white mb-1"
            >
              Group Name <span class="text-[#df484a]">*</span>
            </label>
            <input
              id="group-name"
              v-model="groupNameInput"
              type="text"
              placeholder="e.g. Core Services"
              class="w-full rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] px-3 py-2 text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none"
            />
          </div>

          <div
            v-if="groupError"
            class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3 py-2 text-[12px] text-[#df484a]"
          >
            {{ groupError }}
          </div>

          <div
            class="flex justify-end gap-2 pt-2 border-t border-[#e5e5e5] dark:border-[#243044]"
          >
            <button
              type="button"
              class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
              @click="groupModalOpen = false"
            >
              Cancel
            </button>
            <button
              type="submit"
              :disabled="groupSaving"
              class="px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white text-[13px] font-medium cursor-pointer"
            >
              {{ groupSaving ? 'Saving...' : editingGroup ? 'Save' : 'Create Group' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Add/Edit Server Modal (2 Fields: Name + URL) -->
    <ServerModal
      :open="serverModalOpen"
      :group-id="activeGroupForServer?.id ?? ''"
      :group-name="activeGroupForServer?.name ?? ''"
      :editing="editingServer"
      :saving="serverSaving"
      @close="serverModalOpen = false"
      @save="handleSaveServer"
    />

    <!-- Add Client Modal (SSE Targets + API Key + Docker/Install Generator) -->
    <AddClientModal
      :open="clientModalOpen"
      :groups="groups ?? []"
      @close="clientModalOpen = false"
      @group-created="refetch()"
    />

    <!-- Delete Group Confirmation -->
    <div
      v-if="deletingGroup"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
    >
      <div
        class="w-full max-w-sm rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] p-5 shadow-xl"
      >
        <h3 class="text-[16px] font-bold text-[#131a26] dark:text-white">Delete Group?</h3>
        <p class="mt-1.5 text-[13px] text-[#687790] dark:text-[#94a3b8]">
          Remove <strong class="text-[#131a26] dark:text-white">{{ deletingGroup.name }}</strong> and
          all servers inside it? This cannot be undone.
        </p>
        <div class="mt-4 flex justify-end gap-2">
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
            @click="deletingGroup = null"
          >
            Cancel
          </button>
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg bg-[#df484a] hover:bg-[#d02427] text-white text-[13px] font-medium cursor-pointer"
            @click="confirmDeleteGroup"
          >
            Delete
          </button>
        </div>
      </div>
    </div>

    <!-- Delete Server Confirmation -->
    <div
      v-if="deletingServer"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4"
    >
      <div
        class="w-full max-w-sm rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] p-5 shadow-xl"
      >
        <h3 class="text-[16px] font-bold text-[#131a26] dark:text-white">Delete Server?</h3>
        <p class="mt-1.5 text-[13px] text-[#687790] dark:text-[#94a3b8]">
          Remove
          <strong class="text-[#131a26] dark:text-white">{{ deletingServer.name }}</strong> and all
          its check history?
        </p>
        <div class="mt-4 flex justify-end gap-2">
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
            @click="deletingServer = null"
          >
            Cancel
          </button>
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg bg-[#df484a] hover:bg-[#d02427] text-white text-[13px] font-medium cursor-pointer"
            @click="confirmDeleteServer"
          >
            Delete
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
