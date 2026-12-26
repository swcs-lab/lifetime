<script setup lang="ts">
defineOptions({ name: 'AppAnalyticsPage' })
import { useQuery } from '@pinia/colada'
import { ChevronDown } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import ResponseTimeChart from '@/components/status/ResponseTimeChart.vue'
import YearSelect from '@/components/status/YearSelect.vue'
import { fetchMonitorDetail, fetchMonitorList } from '@/services/status.service'

const selectedYear = ref(new Date().getUTCFullYear())

const { data: overview } = useQuery({
  key: () => ['app-analytics-list', selectedYear.value],
  query: () => fetchMonitorList(1, 50, selectedYear.value),
})

const selectedId = ref<number | null>(null)
const activeMonitorId = computed(() => selectedId.value ?? overview.value?.monitors[0]?.id ?? null)

const { data: detail } = useQuery({
  key: () => ['app-analytics-detail', activeMonitorId.value, selectedYear.value],
  query: () => fetchMonitorDetail(activeMonitorId.value!, 1, 10, selectedYear.value),
  enabled: () => activeMonitorId.value !== null,
})

const maxLatency = computed(() => {
  const list = overview.value?.monitors ?? []
  return Math.max(...list.map((m) => m.last_response_time_ms), 100)
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-[22px] font-bold text-[#131a26] dark:text-white">Analytics</h1>
        <p class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
          Uptime windows and response-time latency comparison grouped across your servers.
        </p>
      </div>
      <YearSelect v-model="selectedYear" />
    </div>

    <!-- Overall Uptime Windows -->
    <div class="status-card p-5">
      <h2 class="text-[15px] font-bold text-[#131a26] dark:text-white mb-3">
        Overall Uptime Summary
      </h2>
      <div
        class="grid grid-cols-2 sm:grid-cols-4 gap-4 sm:divide-x sm:divide-[#e5e5e5] dark:sm:divide-[#243044]"
      >
        <div class="sm:pr-4">
          <div class="text-[20px] font-bold text-[#131a26] dark:text-white">
            {{ overview?.overall_uptime.last_24_hours ?? '0.000%' }}
          </div>
          <div class="text-[12px] text-[#687790] dark:text-[#94a3b8]">Last 24 hours</div>
        </div>
        <div class="sm:px-4">
          <div class="text-[20px] font-bold text-[#131a26] dark:text-white">
            {{ overview?.overall_uptime.last_7_days ?? '0.000%' }}
          </div>
          <div class="text-[12px] text-[#687790] dark:text-[#94a3b8]">Last 7 days</div>
        </div>
        <div class="sm:px-4">
          <div class="text-[20px] font-bold text-[#131a26] dark:text-white">
            {{ overview?.overall_uptime.last_30_days ?? '0.000%' }}
          </div>
          <div class="text-[12px] text-[#687790] dark:text-[#94a3b8]">Last 30 days</div>
        </div>
        <div class="sm:pl-4">
          <div class="text-[20px] font-bold text-[#131a26] dark:text-white">
            {{ overview?.overall_uptime.last_90_days ?? '0.000%' }}
          </div>
          <div class="text-[12px] text-[#687790] dark:text-[#94a3b8]">Last 90 days</div>
        </div>
      </div>
    </div>

    <!-- Latency Chart per Selected Server -->
    <div class="status-card p-5 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 class="text-[16px] font-bold text-[#131a26] dark:text-white">Response Time Trend</h2>
        <div v-if="overview && overview.monitors.length > 0" class="relative w-full sm:w-auto sm:min-w-[220px]">
          <select
            :value="activeMonitorId ?? ''"
            class="appearance-none w-full pl-3 pr-9 py-1.5 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#0b0f17] text-[13px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none cursor-pointer"
            @change="selectedId = Number(($event.target as HTMLSelectElement).value)"
          >
            <option v-for="m in overview.monitors" :key="m.id" :value="m.id">
              {{ m.group_name }} · {{ m.name }}
            </option>
          </select>
          <ChevronDown
            class="w-4 h-4 text-[#687790] dark:text-[#94a3b8] pointer-events-none absolute right-3 top-1/2 -translate-y-1/2"
          />
        </div>
      </div>

      <ResponseTimeChart :points="detail?.response_time.points ?? []" />

      <div
        class="grid grid-cols-3 gap-4 pt-3 border-t border-[#e5e5e5] dark:border-[#243044] text-[13px]"
      >
        <div>
          <div class="font-bold text-[16px] text-[#131a26] dark:text-white">
            {{ detail?.response_time.avg_ms ?? 0 }} ms
          </div>
          <div class="text-[#687790] dark:text-[#94a3b8]">Average</div>
        </div>
        <div>
          <div class="font-bold text-[16px] text-[#131a26] dark:text-white">
            {{ detail?.response_time.max_ms ?? 0 }} ms
          </div>
          <div class="text-[#687790] dark:text-[#94a3b8]">Peak</div>
        </div>
        <div>
          <div class="font-bold text-[16px] text-[#131a26] dark:text-white">
            {{ detail?.response_time.min_ms ?? 0 }} ms
          </div>
          <div class="text-[#687790] dark:text-[#94a3b8]">Minimum</div>
        </div>
      </div>
    </div>

    <!-- Server Latency Comparison -->
    <div class="status-card p-5 space-y-3">
      <h2 class="text-[16px] font-bold text-[#131a26] dark:text-white">
        Server Latency Comparison
      </h2>
      <div
        v-if="!overview || overview.monitors.length === 0"
        class="py-4 text-center text-[13px] text-[#687790] dark:text-[#94a3b8]"
      >
        No servers added yet.
      </div>
      <div v-for="m in overview?.monitors" :key="m.id" class="space-y-1">
        <div class="flex items-center justify-between text-[13px]">
          <span class="font-medium text-[#131a26] dark:text-white">
            <span class="text-[#687790] dark:text-[#94a3b8] mr-1.5">[{{ m.group_name }}]</span>
            {{ m.name }}
          </span>
          <span class="text-[#687790] dark:text-[#94a3b8]">{{ m.last_response_time_ms }} ms</span>
        </div>
        <div class="w-full h-2.5 rounded-full bg-[#f1f4f8] dark:bg-[#1e293b] overflow-hidden">
          <div
            class="h-full rounded-full bg-[#3bd671]"
            :style="{ width: `${Math.min((m.last_response_time_ms / maxLatency) * 100, 100)}%` }"
          />
        </div>
      </div>
    </div>
  </div>
</template>
