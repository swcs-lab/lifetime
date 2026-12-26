<script setup lang="ts">
defineOptions({ name: 'AppAnalyticsPage' })
import { useQuery } from '@pinia/colada'
import { computed, ref } from 'vue'
import ResponseTimeChart from '@/components/status/ResponseTimeChart.vue'
import { fetchMonitorDetail, fetchMonitorList } from '@/services/status.service'

const { data: overview } = useQuery({
  key: () => ['app-analytics-list'],
  query: () => fetchMonitorList(1, 50),
})

const selectedId = ref<number | null>(null)
const activeMonitorId = computed(() => selectedId.value ?? overview.value?.monitors[0]?.id ?? null)

const { data: detail } = useQuery({
  key: () => ['app-analytics-detail', activeMonitorId.value],
  query: () => fetchMonitorDetail(activeMonitorId.value!, 1, 10),
  enabled: () => activeMonitorId.value !== null,
})

const maxLatency = computed(() => {
  const list = overview.value?.monitors ?? []
  return Math.max(...list.map((m) => m.last_response_time_ms), 100)
})
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-[22px] font-bold text-[#131a26]">Analytics</h1>
      <p class="text-[13px] text-[#687790]">
        Uptime windows and response-time latency comparison grouped across your servers.
      </p>
    </div>

    <!-- Overall Uptime Windows -->
    <div class="status-card p-5">
      <h2 class="text-[15px] font-bold text-[#131a26] mb-3">Overall Uptime Summary</h2>
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-4 sm:divide-x sm:divide-[#e5e5e5]">
        <div class="sm:pr-4">
          <div class="text-[20px] font-bold text-[#131a26]">
            {{ overview?.overall_uptime.last_24_hours ?? '100.000%' }}
          </div>
          <div class="text-[12px] text-[#687790]">Last 24 hours</div>
        </div>
        <div class="sm:px-4">
          <div class="text-[20px] font-bold text-[#131a26]">
            {{ overview?.overall_uptime.last_7_days ?? '100.000%' }}
          </div>
          <div class="text-[12px] text-[#687790]">Last 7 days</div>
        </div>
        <div class="sm:px-4">
          <div class="text-[20px] font-bold text-[#131a26]">
            {{ overview?.overall_uptime.last_30_days ?? '100.000%' }}
          </div>
          <div class="text-[12px] text-[#687790]">Last 30 days</div>
        </div>
        <div class="sm:pl-4">
          <div class="text-[20px] font-bold text-[#131a26]">
            {{ overview?.overall_uptime.last_90_days ?? '100.000%' }}
          </div>
          <div class="text-[12px] text-[#687790]">Last 90 days</div>
        </div>
      </div>
    </div>

    <!-- Latency Chart per Selected Server -->
    <div class="status-card p-5 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 class="text-[16px] font-bold text-[#131a26]">Response Time Trend</h2>
        <select
          v-if="overview && overview.monitors.length > 0"
          :value="activeMonitorId ?? ''"
          class="px-3 py-1.5 rounded-lg border border-[#e5e5e5] bg-white text-[13px] text-[#131a26] w-full sm:w-auto"
          @change="selectedId = Number(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="m in overview.monitors" :key="m.id" :value="m.id">
            {{ m.group_name }} · {{ m.name }}
          </option>
        </select>
      </div>

      <ResponseTimeChart :points="detail?.response_time.points ?? []" />

      <div class="grid grid-cols-3 gap-4 pt-3 border-t border-[#e5e5e5] text-[13px]">
        <div>
          <div class="font-bold text-[16px] text-[#131a26]">
            {{ detail?.response_time.avg_ms ?? 0 }} ms
          </div>
          <div class="text-[#687790]">Average</div>
        </div>
        <div>
          <div class="font-bold text-[16px] text-[#131a26]">
            {{ detail?.response_time.max_ms ?? 0 }} ms
          </div>
          <div class="text-[#687790]">Peak</div>
        </div>
        <div>
          <div class="font-bold text-[16px] text-[#131a26]">
            {{ detail?.response_time.min_ms ?? 0 }} ms
          </div>
          <div class="text-[#687790]">Minimum</div>
        </div>
      </div>
    </div>

    <!-- Server Latency Comparison -->
    <div class="status-card p-5 space-y-3">
      <h2 class="text-[16px] font-bold text-[#131a26]">Server Latency Comparison</h2>
      <div
        v-if="!overview || overview.monitors.length === 0"
        class="py-4 text-center text-[13px] text-[#687790]"
      >
        No servers added yet.
      </div>
      <div v-for="m in overview?.monitors" :key="m.id" class="space-y-1">
        <div class="flex items-center justify-between text-[13px]">
          <span class="font-medium text-[#131a26]">
            <span class="text-[#687790] mr-1.5">[{{ m.group_name }}]</span>{{ m.name }}
          </span>
          <span class="text-[#687790]">{{ m.last_response_time_ms }} ms</span>
        </div>
        <div class="w-full h-2.5 rounded-full bg-[#f1f4f8] overflow-hidden">
          <div
            class="h-full rounded-full bg-[#3bd671]"
            :style="{ width: `${Math.min((m.last_response_time_ms / maxLatency) * 100, 100)}%` }"
          />
        </div>
      </div>
    </div>
  </div>
</template>
