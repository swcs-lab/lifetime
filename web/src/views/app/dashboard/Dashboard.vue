<script setup lang="ts">
defineOptions({ name: 'AppDashboardPage' })
import { useQuery } from '@pinia/colada'
import { Activity, AlertTriangle, CheckCircle2, PauseCircle, Server } from 'lucide-vue-next'
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import {
  fetchEventFeed,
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

const avgLatency = computed(() => {
  const list = overview.value?.monitors ?? []
  if (list.length === 0) return 0
  const sum = list.reduce((acc, m) => acc + m.last_response_time_ms, 0)
  return Math.round(sum / list.length)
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
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-[22px] font-bold text-[#131a26]">Dashboard</h1>
        <p class="text-[13px] text-[#687790]">Real-time overview of server groups and uptime health.</p>
      </div>
      <RouterLink
        to="/app/servers"
        class="px-4 py-2 rounded-lg bg-[#131a26] hover:bg-[#1f2937] text-white text-[13px] font-medium transition-colors"
      >
        Manage Servers
      </RouterLink>
    </div>

    <!-- KPI Cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="status-card p-4">
        <div class="flex items-center justify-between text-[#687790] text-[12px] font-medium">
          <span>Total Servers</span>
          <Server class="w-4 h-4" />
        </div>
        <div class="mt-2 text-[24px] font-bold text-[#131a26]">
          {{ overview?.total_count ?? 0 }}
        </div>
      </div>

      <div class="status-card p-4">
        <div class="flex items-center justify-between text-[#687790] text-[12px] font-medium">
          <span>Operational</span>
          <CheckCircle2 class="w-4 h-4 text-[#3bd671]" />
        </div>
        <div class="mt-2 text-[24px] font-bold text-[#26b859]">
          {{ overview?.up_count ?? 0 }}
        </div>
      </div>

      <div class="status-card p-4">
        <div class="flex items-center justify-between text-[#687790] text-[12px] font-medium">
          <span>Down</span>
          <AlertTriangle class="w-4 h-4 text-[#df484a]" />
        </div>
        <div class="mt-2 text-[24px] font-bold text-[#df484a]">
          {{ overview?.down_count ?? 0 }}
        </div>
      </div>

      <div class="status-card p-4">
        <div class="flex items-center justify-between text-[#687790] text-[12px] font-medium">
          <span>Avg Latency</span>
          <Activity class="w-4 h-4 text-[#10b981]" />
        </div>
        <div class="mt-2 text-[24px] font-bold text-[#131a26]">{{ avgLatency }} ms</div>
      </div>
    </div>

    <!-- Live Server Health by Group (non-accordion) -->
    <div v-if="isPending" class="status-card p-6 text-center text-[14px] text-[#687790]">
      Loading monitors...
    </div>

    <div
      v-else-if="groupedMonitors.length === 0"
      class="status-card p-8 text-center text-[14px] text-[#687790]"
    >
      No servers configured yet.
      <RouterLink to="/app/servers" class="text-[#10b981] font-medium hover:underline ml-1">
        Create a group and add your first server
      </RouterLink>
    </div>

    <div v-else class="space-y-4">
      <div v-for="grp in groupedMonitors" :key="grp.groupName" class="status-card overflow-hidden">
        <div class="px-5 py-3 bg-[#f8f9fb] border-b border-[#e5e5e5] flex items-center justify-between">
          <h2 class="text-[14px] font-bold text-[#131a26]">{{ grp.groupName }}</h2>
          <span class="text-[12px] text-[#687790]">
            {{ grp.monitors.length }} server{{ grp.monitors.length > 1 ? 's' : '' }}
          </span>
        </div>

        <div class="divide-y divide-[#e5e5e5]">
          <div
            v-for="m in grp.monitors"
            :key="m.id"
            class="px-5 py-3.5 flex flex-wrap items-center justify-between gap-3 hover:bg-[#f8f9fb]"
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
                  :to="`/${m.id}`"
                  class="font-semibold text-[14px] text-[#131a26] hover:text-[#10b981] truncate block"
                >
                  {{ m.name }}
                </RouterLink>
                <div class="text-[12px] text-[#687790]">{{ m.check_interval_label }}</div>
              </div>
            </div>

            <div class="flex items-center gap-4 text-[13px]">
              <span class="text-[#687790]">{{ m.last_response_time_ms }} ms</span>
              <span class="font-bold text-[#131a26]">{{ m.uptime_90_days }}</span>
              <span
                v-if="m.status === 'paused'"
                class="inline-flex items-center gap-1 text-[12px] text-[#687790]"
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
        <h2 class="text-[16px] font-bold text-[#131a26]">Recent Incidents & Events</h2>
        <RouterLink to="/app/reports" class="text-[13px] text-[#10b981] hover:underline">
          View reports
        </RouterLink>
      </div>
      <div v-if="!feed || feed.events.length === 0" class="text-[13px] text-[#687790]">
        No recent incidents recorded.
      </div>
      <div v-else class="space-y-2.5">
        <div
          v-for="ev in feed.events.slice(0, 5)"
          :key="ev.id"
          class="flex flex-wrap items-center justify-between gap-2 text-[13px] pb-2.5 border-b border-[#e5e5e5] last:border-b-0 last:pb-0"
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
            <span class="font-semibold text-[#131a26]">{{ ev.monitor_name }}</span>
            <span class="text-[#687790]">— {{ ev.reason_short }}</span>
          </div>
          <span class="text-[12px] text-[#687790]">{{ ev.date }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
