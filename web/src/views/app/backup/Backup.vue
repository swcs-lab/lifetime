<script setup lang="ts">
defineOptions({ name: 'AppBackupPage' })
import { useQuery } from '@pinia/colada'
import { Database, Download, RefreshCw } from 'lucide-vue-next'
import { ref } from 'vue'
import { downloadBackupFile, listBackups } from '@/services/admin.service'

const { data: files, isPending, refetch } = useQuery({
  key: () => ['app-admin-backups'],
  query: () => listBackups(),
})

const downloading = ref<string | null>(null)

async function handleDownload(filename: string) {
  downloading.value = filename
  try {
    await downloadBackupFile(filename)
  } finally {
    downloading.value = null
  }
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-[22px] font-bold text-[#131a26] dark:text-white">Backup</h1>
        <p class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
          Download SQLite database files (master configuration and per-year record archives).
        </p>
      </div>

      <button
        type="button"
        class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] text-[13px] font-medium text-[#131a26] dark:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] cursor-pointer"
        @click="refetch()"
      >
        <RefreshCw class="w-4 h-4" />
        <span>Refresh</span>
      </button>
    </div>

    <div class="status-card overflow-x-auto">
      <div v-if="isPending" class="p-8 text-center text-[#687790] dark:text-[#94a3b8] text-[14px]">
        Scanning storage directory...
      </div>

      <div
        v-else-if="!files || files.length === 0"
        class="p-8 text-center text-[#687790] dark:text-[#94a3b8] text-[14px]"
      >
        No SQLite database files found in storage.
      </div>

      <table v-else class="w-full text-left border-collapse text-[13px]">
        <thead>
          <tr
            class="border-b border-[#e5e5e5] dark:border-[#243044] text-[#687790] dark:text-[#94a3b8] text-[12px] uppercase"
          >
            <th class="py-3 px-4 font-medium">Database File</th>
            <th class="py-3 px-4 font-medium">Type</th>
            <th class="py-3 px-4 font-medium">Size</th>
            <th class="py-3 px-4 font-medium hidden sm:table-cell">Last Modified</th>
            <th class="py-3 px-4 font-medium text-right">Download</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[#e5e5e5] dark:divide-[#243044]">
          <tr
            v-for="f in files"
            :key="f.name"
            class="hover:bg-[#f8f9fb] dark:hover:bg-[#182130]"
          >
            <td class="py-3 px-4 font-semibold text-[#131a26] dark:text-white">
              <div class="flex items-center gap-2">
                <Database class="w-4 h-4 text-[#10b981] shrink-0" />
                <span>{{ f.name }}</span>
              </div>
            </td>
            <td class="py-3 px-4">
              <span
                class="px-2 py-0.5 rounded text-[11px] font-bold uppercase"
                :class="
                  f.kind === 'main'
                    ? 'bg-[#131a26]/10 dark:bg-white/10 text-[#131a26] dark:text-white'
                    : 'bg-[#10b981]/15 text-[#059669] dark:text-[#3bd671]'
                "
              >
                {{ f.kind === 'main' ? 'Master Config' : 'Yearly Records' }}
              </span>
            </td>
            <td class="py-3 px-4 text-[#687790] dark:text-[#94a3b8]">{{ f.size_human }}</td>
            <td class="py-3 px-4 text-[#687790] dark:text-[#94a3b8] hidden sm:table-cell">
              {{ f.modified_at }}
            </td>
            <td class="py-3 px-4 text-right">
              <button
                type="button"
                :disabled="downloading === f.name"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[#10b981] hover:bg-[#059669] disabled:opacity-60 text-white text-[12px] font-medium cursor-pointer"
                @click="handleDownload(f.name)"
              >
                <Download class="w-3.5 h-3.5" />
                <span>{{ downloading === f.name ? 'Downloading...' : 'Download' }}</span>
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
