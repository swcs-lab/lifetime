<script setup lang="ts">
defineOptions({ name: 'AppReportsPage' })
import { useQuery } from '@pinia/colada'
import { Download } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import YearSelect from '@/components/status/YearSelect.vue'
import { fetchEventFeed, fetchMonitorList } from '@/services/status.service'

const statusFilter = ref<'all' | 'down' | 'up'>('all')
const selectedYear = ref(new Date().getUTCFullYear())

const { data: feed, isPending } = useQuery({
  key: () => ['app-reports-feed', selectedYear.value],
  query: () => fetchEventFeed(undefined, undefined, selectedYear.value),
})

const { data: overview } = useQuery({
  key: () => ['app-reports-overview', selectedYear.value],
  query: () => fetchMonitorList(1, 50, selectedYear.value),
})

const filteredEvents = computed(() => {
  const events = feed.value?.events ?? []
  if (statusFilter.value === 'all') return events
  return events.filter((e) => e.label === statusFilter.value)
})

function exportCsv() {
  const rows = [
    ['Event', 'Monitor', 'Date', 'Reason Code', 'Reason', 'Duration'],
    ...filteredEvents.value.map((e) => [
      e.label,
      e.monitor_name,
      e.date,
      e.reason_code,
      e.reason_short,
      e.duration,
    ]),
  ]
  const csv = rows.map((r) => r.map((c) => `"${String(c).replace(/"/g, '""')}"`).join(',')).join('\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `lifetime-incident-report-${new Date().toISOString().slice(0, 10)}.csv`
  a.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-[22px] font-bold text-[#131a26]">Reports</h1>
        <p class="text-[13px] text-[#687790]">SLA uptime summary by group and exportable incident logs.</p>
      </div>

      <div class="flex items-center gap-2">
        <YearSelect v-model="selectedYear" />
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-[#131a26] hover:bg-[#1f2937] text-white text-[13px] font-medium cursor-pointer"
          @click="exportCsv"
        >
          <Download class="w-4 h-4" />
          <span>Export CSV</span>
        </button>
      </div>
    </div>

    <!-- SLA Table -->
    <div class="status-card overflow-x-auto">
      <div class="px-5 py-4 border-b border-[#e5e5e5]">
        <h2 class="text-[16px] font-bold text-[#131a26]">90-Day SLA Summary</h2>
      </div>
      <table class="w-full text-left border-collapse text-[13px]">
        <thead>
          <tr class="border-b border-[#e5e5e5] text-[#687790] text-[12px] uppercase">
            <th class="py-3 px-4 font-medium">Group</th>
            <th class="py-3 px-4 font-medium">Server</th>
            <th class="py-3 px-4 font-medium">Status</th>
            <th class="py-3 px-4 font-medium">90d Uptime</th>
            <th class="py-3 px-4 font-medium">Latency</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[#e5e5e5]">
          <tr v-for="m in overview?.monitors" :key="m.id" class="hover:bg-[#f8f9fb]">
            <td class="py-3 px-4 text-[#687790]">{{ m.group_name }}</td>
            <td class="py-3 px-4 font-semibold text-[#131a26]">{{ m.name }}</td>
            <td class="py-3 px-4">
              <span
                class="px-2 py-0.5 rounded text-[11px] font-bold uppercase"
                :class="
                  m.status === 'down'
                    ? 'bg-[#df484a]/10 text-[#df484a]'
                    : m.status === 'paused'
                      ? 'bg-[#f1f4f8] text-[#687790]'
                      : 'bg-[#3bd671]/15 text-[#26b859]'
                "
              >
                {{ m.status }}
              </span>
            </td>
            <td class="py-3 px-4 font-bold text-[#131a26]">{{ m.uptime_90_days }}</td>
            <td class="py-3 px-4 text-[#687790]">{{ m.last_response_time_ms }} ms</td>
          </tr>
          <tr v-if="!overview || overview.monitors.length === 0">
            <td colspan="5" class="py-8 text-center text-[#687790]">No servers configured yet.</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Incident Log -->
    <div class="status-card overflow-x-auto">
      <div class="px-5 py-4 border-b border-[#e5e5e5] flex flex-wrap items-center justify-between gap-3">
        <h2 class="text-[16px] font-bold text-[#131a26]">Incident & Event History</h2>
        <div class="flex items-center gap-1.5 text-[12px]">
          <button
            v-for="opt in (['all', 'down', 'up'] as const)"
            :key="opt"
            type="button"
            class="px-2.5 py-1 rounded-md capitalize cursor-pointer border"
            :class="
              statusFilter === opt
                ? 'bg-[#131a26] text-white border-[#131a26]'
                : 'bg-white text-[#687790] border-[#e5e5e5]'
            "
            @click="statusFilter = opt"
          >
            {{ opt }}
          </button>
        </div>
      </div>

      <div v-if="isPending" class="p-6 text-center text-[#687790] text-[13px]">Loading events...</div>
      <table v-else class="w-full text-left border-collapse text-[13px]">
        <thead>
          <tr class="border-b border-[#e5e5e5] text-[#687790] text-[12px] uppercase">
            <th class="py-3 px-4 font-medium">Event</th>
            <th class="py-3 px-4 font-medium">Server</th>
            <th class="py-3 px-4 font-medium">Date</th>
            <th class="py-3 px-4 font-medium">Reason</th>
            <th class="py-3 px-4 font-medium">Duration</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[#e5e5e5]">
          <tr v-for="ev in filteredEvents" :key="ev.id" class="hover:bg-[#f8f9fb]">
            <td class="py-3 px-4">
              <span
                class="px-2 py-0.5 rounded text-[11px] font-bold uppercase"
                :class="
                  ev.class === 'danger'
                    ? 'bg-[#df484a]/10 text-[#df484a]'
                    : 'bg-[#3bd671]/15 text-[#26b859]'
                "
              >
                {{ ev.label }}
              </span>
            </td>
            <td class="py-3 px-4 font-medium text-[#131a26]">{{ ev.monitor_name }}</td>
            <td class="py-3 px-4 text-[#687790]">{{ ev.date }}</td>
            <td class="py-3 px-4 text-[#131a26]">{{ ev.reason_code }} {{ ev.reason_short }}</td>
            <td class="py-3 px-4 text-[#687790]">{{ ev.duration }}</td>
          </tr>
          <tr v-if="filteredEvents.length === 0">
            <td colspan="5" class="py-8 text-center text-[#687790]">No matching events found.</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
