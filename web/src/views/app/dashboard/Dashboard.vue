<script setup lang="ts">
defineOptions({ name: 'AppDashboardPage' })
import { useQuery } from '@pinia/colada'
import { Activity, AlertTriangle, CheckCircle2, PauseCircle, Server } from 'lucide-vue-next'
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import ResponseTimeChart from '@/components/status/ResponseTimeChart.vue'
import {
  fetchEventFeed,
  fetchMonitorDetail,
  fetchMonitorList,
  type PublicMonitorSummary,
} from '@/services/status.service'

const { data: overview, isPending } = useQuery({
  key: () => ['app-dashboard-overview'],
  query: () => fetchMonitorList(1, 50),
})

const { data: feed } = useQuery({
  key: () => ['app-dashboard-events'],
  query: () => fetchEventFeed(),
})

const primaryMonitorId = computed(() => overview.value?.monitors[0]?.id ?? '')

const { data: primaryDetail } = useQuery({
  key: () => ['app-dashboard-primary-detail', primaryMonitorId.value],
  query: () => fetchMonitorDetail(primaryMonitorId.value),
  enabled: () => Boolean(primaryMonitorId.value),
})

const avgLatency = computed(() => {
  const list = overview.value?.monitors ?? []
  if (list.length === 0) return 0
  const sum = list.reduce((acc, m) => acc + m.last_response_time_ms, 0)
  return Math.round(sum / list.length)
})

const maxLatency = computed(() => {
  const list = overview.value?.monitors ?? []
  return Math.max(100, ...list.map((m) => m.last_response_time_ms))
})

const donutSegments = computed(() => {
  const total = overview.value?.total_count ?? 0
  const up = overview.value?.up_count ?? 0
  const down = overview.value?.down_count ?? 0
  const paused = overview.value?.paused_count ?? 0
  const circ = 2 * Math.PI * 36
  if (total === 0) {
    return {
      total: 0,
      circ,
      upLen: 0,
      downLen: 0,
      pausedLen: 0,
      upOffset: 0,
      downOffset: 0,
      pausedOffset: 0,
    }
  }
  const upLen = (up / total) * circ
  const downLen = (down / total) * circ
  const pausedLen = (paused / total) * circ
  return {
    total,
    circ,
    upLen,
    downLen,
    pausedLen,
    upOffset: 0,
    downOffset: -upLen,
    pausedOffset: -(upLen + downLen),
  }
})

const groupedMonitors = computed(() => {
  const map = new Map<string, PublicMonitorSummary[]>()
  for (const m of overview.value?.monitors ?? []) {
    const key = m.group_name || 'Servers'
    const arr = map.get(key) ?? []
    arr.push(m)
    map.set(key, arr)
  }
  return Array.from(map.entries()).map(([groupName, monitors]) => ({ groupName, monitors }))
})
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-[22px] font-bold text-[#131a26] dark:text-white">Dashboard</h1>
      <p class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
        Real-time overview of server groups and uptime health.
      </p>
    </div>

    <!-- KPI Cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="status-card p-4">
        <div
          class="flex items-center justify-between text-[#687790] dark:text-[#94a3b8] text-[12px] font-medium"
        >
          <span>Total Servers</span>
          <Server class="w-4 h-4" />
        </div>
        <div class="mt-2 text-[24px] font-bold text-[#131a26] dark:text-white">
          {{ overview?.total_count ?? 0 }}
        </div>
      </div>

      <div class="status-card p-4">
        <div
          class="flex items-center justify-between text-[#687790] dark:text-[#94a3b8] text-[12px] font-medium"
        >
          <span>Operational</span>
          <CheckCircle2 class="w-4 h-4 text-[#3bd671]" />
        </div>
        <div class="mt-2 text-[24px] font-bold text-[#26b859]">
          {{ overview?.up_count ?? 0 }}
        </div>
      </div>

      <div class="status-card p-4">
        <div
          class="flex items-center justify-between text-[#687790] dark:text-[#94a3b8] text-[12px] font-medium"
        >
          <span>Down</span>
          <AlertTriangle class="w-4 h-4 text-[#df484a]" />
        </div>
        <div class="mt-2 text-[24px] font-bold text-[#df484a]">
          {{ overview?.down_count ?? 0 }}
        </div>
      </div>

      <div class="status-card p-4">
        <div
          class="flex items-center justify-between text-[#687790] dark:text-[#94a3b8] text-[12px] font-medium"
        >
          <span>Avg Latency</span>
          <Activity class="w-4 h-4 text-[#10b981]" />
        </div>
        <div class="mt-2 text-[24px] font-bold text-[#131a26] dark:text-white">
          {{ avgLatency }} ms
        </div>
      </div>
    </div>

    <!-- Visual Charts Grid -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <!-- Status Distribution Donut -->
      <div class="status-card p-5">
        <h2 class="text-[15px] font-bold text-[#131a26] dark:text-white mb-4">
          Status Distribution
        </h2>
        <div class="flex items-center gap-6">
          <div class="relative w-28 h-28 shrink-0">
            <svg viewBox="0 0 96 96" class="w-full h-full -rotate-90">
              <circle
                cx="48"
                cy="48"
                r="36"
                fill="none"
                stroke="currentColor"
                stroke-width="12"
                class="text-[#f1f4f8] dark:text-[#1e293b]"
              />
              <circle
                v-if="donutSegments.upLen > 0"
                cx="48"
                cy="48"
                r="36"
                fill="none"
                stroke="#3bd671"
                stroke-width="12"
                :stroke-dasharray="`${donutSegments.upLen} ${donutSegments.circ}`"
                :stroke-dashoffset="donutSegments.upOffset"
              />
              <circle
                v-if="donutSegments.downLen > 0"
                cx="48"
                cy="48"
                r="36"
                fill="none"
                stroke="#df484a"
                stroke-width="12"
                :stroke-dasharray="`${donutSegments.downLen} ${donutSegments.circ}`"
                :stroke-dashoffset="donutSegments.downOffset"
              />
              <circle
                v-if="donutSegments.pausedLen > 0"
                cx="48"
                cy="48"
                r="36"
                fill="none"
                stroke="#9ca3af"
                stroke-width="12"
                :stroke-dasharray="`${donutSegments.pausedLen} ${donutSegments.circ}`"
                :stroke-dashoffset="donutSegments.pausedOffset"
              />
            </svg>
            <div class="absolute inset-0 flex flex-col items-center justify-center">
              <span class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ donutSegments.total }}
              </span>
              <span class="text-[10px] text-[#687790] dark:text-[#94a3b8] uppercase">Total</span>
            </div>
          </div>

          <div class="flex-1 space-y-2 text-[13px]">
            <div class="flex items-center justify-between">
              <span class="inline-flex items-center gap-2 text-[#687790] dark:text-[#94a3b8]">
                <span class="w-2.5 h-2.5 rounded-full bg-[#3bd671]" /> Operational
              </span>
              <span class="font-bold text-[#131a26] dark:text-white">
                {{ overview?.up_count ?? 0 }}
              </span>
            </div>
            <div class="flex items-center justify-between">
              <span class="inline-flex items-center gap-2 text-[#687790] dark:text-[#94a3b8]">
                <span class="w-2.5 h-2.5 rounded-full bg-[#df484a]" /> Down
              </span>
              <span class="font-bold text-[#131a26] dark:text-white">
                {{ overview?.down_count ?? 0 }}
              </span>
            </div>
            <div class="flex items-center justify-between">
              <span class="inline-flex items-center gap-2 text-[#687790] dark:text-[#94a3b8]">
                <span class="w-2.5 h-2.5 rounded-full bg-[#9ca3af]" /> Paused
              </span>
              <span class="font-bold text-[#131a26] dark:text-white">
                {{ overview?.paused_count ?? 0 }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Latency Comparison Bars -->
      <div class="status-card p-5">
        <h2 class="text-[15px] font-bold text-[#131a26] dark:text-white mb-4">
          Server Latency Overview
        </h2>
        <div
          v-if="!overview || overview.monitors.length === 0"
          class="text-[13px] text-[#687790] dark:text-[#94a3b8] py-6 text-center"
        >
          No server latency data yet.
        </div>
        <div v-else class="space-y-3">
          <div v-for="m in overview.monitors.slice(0, 5)" :key="m.id">
            <div class="flex items-center justify-between text-[12px] mb-1">
              <span class="font-medium text-[#131a26] dark:text-white truncate pr-2">
                {{ m.name }}
              </span>
              <span class="text-[#687790] dark:text-[#94a3b8] shrink-0">
                {{ m.last_response_time_ms }} ms
              </span>
            </div>
            <div class="w-full h-2 rounded-full bg-[#f1f4f8] dark:bg-[#1e293b] overflow-hidden">
              <div
                class="h-full rounded-full transition-all"
                :class="m.status === 'down' ? 'bg-[#df484a]' : 'bg-[#10b981]'"
                :style="{
                  width: `${Math.min(100, Math.round((m.last_response_time_ms / maxLatency) * 100))}%`,
                }"
              />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Primary Monitor Response Time Trend -->
    <div v-if="primaryDetail" class="status-card p-5">
      <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
        <h2 class="text-[15px] font-bold text-[#131a26] dark:text-white">
          Response Time Trend · {{ primaryDetail.monitor.name }}
        </h2>
        <span class="text-[12px] text-[#687790] dark:text-[#94a3b8]">
          Avg {{ primaryDetail.response_time.avg_ms }} ms · Max
          {{ primaryDetail.response_time.max_ms }} ms
        </span>
      </div>
      <ResponseTimeChart :points="primaryDetail.response_time.points" />
    </div>

    <!-- Live Server Health by Group (non-accordion) -->
    <div
      v-if="isPending"
      class="status-card p-6 text-center text-[14px] text-[#687790] dark:text-[#94a3b8]"
    >
      Loading monitors...
    </div>

    <div
      v-else-if="groupedMonitors.length === 0"
      class="status-card p-8 text-center text-[14px] text-[#687790] dark:text-[#94a3b8]"
    >
      No servers configured yet.
      <RouterLink to="/app/servers" class="text-[#10b981] font-medium hover:underline ml-1">
        Create a group and add your first server
      </RouterLink>
    </div>

    <div v-else class="space-y-4">
      <div v-for="grp in groupedMonitors" :key="grp.groupName" class="status-card overflow-hidden">
        <div
          class="px-5 py-3 bg-[#f8f9fb] dark:bg-[#0b0f17]/60 border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between"
        >
          <h2 class="text-[14px] font-bold text-[#131a26] dark:text-white">{{ grp.groupName }}</h2>
          <span class="text-[12px] text-[#687790] dark:text-[#94a3b8]">
            {{ grp.monitors.length }} server{{ grp.monitors.length > 1 ? 's' : '' }}
          </span>
        </div>

        <div class="divide-y divide-[#e5e5e5] dark:divide-[#243044]">
          <div
            v-for="m in grp.monitors"
            :key="m.id"
            class="px-5 py-3.5 flex flex-wrap items-center justify-between gap-3 hover:bg-[#f8f9fb] dark:hover:bg-[#1e293b]/50"
          >
            <div class="flex items-center gap-3 min-w-0">
              <span
                class="w-2.5 h-2.5 rounded-full shrink-0"
                :class="{
                  'bg-[#3bd671]': m.status === 'up',
                  'bg-[#df484a]': m.status === 'down',
                  'bg-[#9ca3af]': m.status === 'paused',
                }"
              />
              <div class="min-w-0">
                <RouterLink
                  :to="`/server/${m.uuid || m.id}`"
                  class="font-semibold text-[14px] text-[#131a26] dark:text-white hover:text-[#10b981] truncate block"
                >
                  {{ m.name }}
                </RouterLink>
                <div class="text-[12px] text-[#687790] dark:text-[#94a3b8]">
                  {{ m.check_interval_label }}
                </div>
              </div>
            </div>

            <div class="flex items-center gap-4 text-[13px]">
              <span class="text-[#687790] dark:text-[#94a3b8]">
                {{ m.last_response_time_ms }} ms
              </span>
              <span class="font-bold text-[#131a26] dark:text-white">{{ m.uptime_90_days }}</span>
              <span
                v-if="m.status === 'paused'"
                class="inline-flex items-center gap-1 text-[12px] text-[#687790] dark:text-[#94a3b8]"
              >
                <PauseCircle class="w-3.5 h-3.5" /> Paused
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Recent Events -->
    <div class="status-card p-5">
      <div class="flex items-center justify-between mb-3">
        <h2 class="text-[16px] font-bold text-[#131a26] dark:text-white">
          Recent Incidents & Events
        </h2>
        <RouterLink to="/app/reports" class="text-[13px] text-[#10b981] hover:underline">
          View reports
        </RouterLink>
      </div>
      <div
        v-if="!feed || feed.events.length === 0"
        class="text-[13px] text-[#687790] dark:text-[#94a3b8]"
      >
        No recent incidents recorded.
      </div>
      <div v-else class="space-y-2.5">
        <div
          v-for="ev in feed.events.slice(0, 5)"
          :key="ev.id"
          class="flex flex-wrap items-center justify-between gap-2 text-[13px] pb-2.5 border-b border-[#e5e5e5] dark:border-[#243044] last:border-b-0 last:pb-0"
        >
          <div class="flex items-center gap-2">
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
            <span class="font-semibold text-[#131a26] dark:text-white">{{ ev.monitor_name }}</span>
            <span class="text-[#687790] dark:text-[#94a3b8]">— {{ ev.reason_short }}</span>
          </div>
          <span class="text-[12px] text-[#687790] dark:text-[#94a3b8]">{{ ev.date }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
