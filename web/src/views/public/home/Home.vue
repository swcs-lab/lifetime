<script setup lang="ts">
defineOptions({ name: 'StatusHomePage' })
import { useQuery } from '@pinia/colada'
import { Calendar as CalendarIcon, Code2 } from 'lucide-vue-next'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import AudioSplash from '@/components/status/AudioSplash.vue'
import StatusFooter from '@/components/status/StatusFooter.vue'
import StatusHeader from '@/components/status/StatusHeader.vue'
import UptimeBar90 from '@/components/status/UptimeBar90.vue'
import YearSelect from '@/components/status/YearSelect.vue'
import {
  fetchEventFeed,
  fetchMonitorList,
  type PublicMonitorSummary,
} from '@/services/status.service'
import { useStatusStore } from '@/stores/statusStore'

const statusStore = useStatusStore()
const page = ref(1)
const selectedYear = ref(new Date().getUTCFullYear())

const { data: overview, isPending, refetch } = useQuery({
  key: () => ['public-monitors', selectedYear.value, page.value],
  query: () => fetchMonitorList(page.value, 50, selectedYear.value),
})

const { data: feed } = useQuery({
  key: () => ['public-events-7d', selectedYear.value],
  query: () => {
    const to = new Date()
    if (selectedYear.value < to.getUTCFullYear()) {
      const end = new Date(Date.UTC(selectedYear.value, 11, 31, 23, 59, 59))
      const start = new Date(end.getTime() - 7 * 86400 * 1000)
      return fetchEventFeed(start.toISOString(), end.toISOString(), selectedYear.value)
    }
    const from = new Date(to.getTime() - 7 * 86400 * 1000)
    return fetchEventFeed(from.toISOString(), to.toISOString(), selectedYear.value)
  },
})

watch(
  () => [
    (overview.value?.down_count ?? 0) > 0,
    statusStore.soundUnlocked,
    statusStore.alertSoundEnabled,
  ] as const,
  ([hasDown]) => {
    statusStore.syncAlarmState(hasDown)
  },
  { immediate: true },
)

let timer: number | undefined
onMounted(() => {
  statusStore.resetCountdown()
  timer = window.setInterval(() => {
    if (statusStore.tickCountdown()) {
      void refetch()
    }
  }, 1000)
})

onUnmounted(() => {
  if (timer) window.clearInterval(timer)
  statusStore.stopAlarm()
})

const firstMonitorId = computed(() => overview.value?.monitors[0]?.id ?? null)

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

const overallHeadline = computed(() => {
  const ov = overview.value
  if (!ov) return 'Loading...'
  if (ov.total_count === 0) return 'No monitors configured'
  if (ov.down_count > 0) return `${ov.down_count} monitor${ov.down_count > 1 ? 's' : ''} down`
  if (ov.paused_count === ov.total_count) return 'Monitoring paused'
  return 'All systems operational'
})

const formattedUpdated = computed(() => {
  if (!overview.value?.updated_at) return ''
  return new Date(overview.value.updated_at).toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
})
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <AudioSplash />

    <StatusHeader
      :title="overview?.title ?? 'Lifetime'"
      subtitle="Service status"
      :last-updated="formattedUpdated"
      :countdown="statusStore.countdown"
      :show-countdown="Boolean(overview && overview.total_count > 0)"
    />

    <main class="max-w-[980px] w-full mx-auto px-4 flex-1">
      <!-- Overall Status Banner -->
      <section class="status-card p-6 mb-7 flex flex-wrap items-center justify-between gap-4">
        <div class="flex items-center gap-4">
          <span class="relative inline-flex items-center justify-center w-7 h-7 shrink-0">
            <span
              v-if="overview && overview.total_count > 0 && overview.overall_status !== 'paused'"
              class="absolute inset-0 rounded-full pointer-events-none"
              :class="{
                'bg-[#3bd671] heartbeat-slow': overview.overall_status === 'operational',
                'bg-[#f59e0b] heartbeat-medium': overview.overall_status === 'degraded',
                'bg-[#df484a] heartbeat-fast': overview.overall_status === 'down',
              }"
            />
            <span
              class="relative w-7 h-7 rounded-full inline-block"
              :class="{
                'bg-[#3bd671] shadow-[0_0_0_6px_rgba(59,214,113,0.18)]':
                  overview && overview.total_count > 0 && overview.overall_status === 'operational',
                'bg-[#f59e0b] shadow-[0_0_0_6px_rgba(245,158,11,0.18)]':
                  overview?.overall_status === 'degraded',
                'bg-[#df484a] shadow-[0_0_0_6px_rgba(223,72,74,0.18)]':
                  overview?.overall_status === 'down',
                'bg-[#9ca3af]':
                  !overview || overview.total_count === 0 || overview.overall_status === 'paused',
              }"
            />
          </span>
          <h2 class="text-[22px] font-bold text-[#131a26] dark:text-white m-0">
            {{ overallHeadline }}
          </h2>
        </div>

        <div class="text-[14px] text-[#687790] dark:text-[#94a3b8] max-w-md sm:text-right">
          <template v-if="overview?.latest_downtime">
            It was recorded (for the monitor
            <strong class="text-[#131a26] dark:text-white">{{ overview.latest_downtime.monitor_name }}</strong>)
            on {{ overview.latest_downtime.recorded_at }} and the downtime lasted for
            <strong class="text-[#131a26] dark:text-white">{{ overview.latest_downtime.duration }}</strong>.
          </template>
          <template v-else> No downtime recorded. </template>
        </div>
      </section>

      <!-- Monitors List Grouped (non-accordion) -->
      <section id="monitors" class="mb-7">
        <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
          <h2 class="text-[18px] font-bold text-[#131a26] dark:text-white">
            Uptime
            <small class="text-[#687790] dark:text-[#94a3b8] font-normal ml-1">Last 90 days</small>
          </h2>
          <div class="flex items-center gap-3">
            <YearSelect v-model="selectedYear" />
            <RouterLink
              v-if="firstMonitorId"
              :to="`/server/${firstMonitorId}/calendar`"
              class="inline-flex items-center gap-1.5 text-[14px] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white transition-colors"
            >
              <CalendarIcon class="w-4 h-4" />
              <span>Calendar</span>
            </RouterLink>
            <RouterLink
              to="/integration"
              class="inline-flex items-center gap-1.5 text-[14px] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white transition-colors"
            >
              <Code2 class="w-4 h-4" />
              <span>Integration</span>
            </RouterLink>
          </div>
        </div>

        <!-- Color Gradation Legend -->
        <div
          class="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-[11px] text-[#687790] dark:text-[#94a3b8] mb-3"
        >
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-[2px] bg-[#3bd671]" /> 100% Operational
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-[2px] bg-[#84cc16]" /> 99%+ Minor
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-[2px] bg-[#f59e0b]" /> 95%+ Degraded
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-[2px] bg-[#f97316]" /> 80%+ Partial
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-[2px] bg-[#df484a]" /> &lt;80% Outage
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-[2px] bg-[#e5e5e5] dark:bg-[#243044]" /> No data
          </span>
        </div>

        <div v-if="isPending" class="status-card p-6 space-y-4">
          <div v-for="n in 3" :key="n" class="space-y-2 animate-pulse">
            <div class="h-4 w-44 bg-[#e5e5e5] dark:bg-[#243044] rounded" />
            <div class="h-8 w-full bg-[#f0f2f5] dark:bg-[#1e293b] rounded" />
          </div>
        </div>

        <div
          v-else-if="groupedMonitors.length === 0"
          class="status-card p-8 text-center text-[14px] text-[#687790] dark:text-[#94a3b8]"
        >
          No monitors configured yet.
          <RouterLink to="/login" class="text-[#10b981] font-medium hover:underline ml-1">
            Sign in to add your first server
          </RouterLink>
        </div>

        <div v-else class="space-y-5">
          <div v-for="grp in groupedMonitors" :key="grp.groupName" class="status-card overflow-hidden">
            <div
              class="px-5 py-3 bg-[#f8f9fb] dark:bg-[#182130] border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between"
            >
              <h3 class="text-[14px] font-bold text-[#131a26] dark:text-white">{{ grp.groupName }}</h3>
              <span class="text-[12px] text-[#687790] dark:text-[#94a3b8]">
                {{ grp.monitors.length }} server{{ grp.monitors.length > 1 ? 's' : '' }}
              </span>
            </div>

            <div class="divide-y divide-[#e5e5e5] dark:divide-[#243044]">
              <div v-for="m in grp.monitors" :key="m.id" class="p-5">
                <div class="flex flex-wrap items-center justify-between gap-2 mb-2.5">
                  <div class="flex items-center gap-2.5 min-w-0">
                    <RouterLink
                      :to="`/server/${m.id}`"
                      class="text-[16px] font-bold text-[#131a26] dark:text-white hover:text-[#26b859] transition-colors truncate"
                    >
                      {{ m.name }}
                    </RouterLink>
                    <span class="text-[13px] text-[#687790] dark:text-[#94a3b8]">
                      {{ m.uptime_90_days }}
                    </span>
                  </div>

                  <div class="flex items-center gap-2">
                    <span
                      class="inline-flex items-center gap-1.5 text-[13px] font-bold"
                      :class="{
                        'text-[#26b859]': m.status === 'up',
                        'text-[#df484a]': m.status === 'down',
                        'text-[#687790] dark:text-[#94a3b8]': m.status === 'paused',
                      }"
                    >
                      <span
                        class="w-2 h-2 rounded-full"
                        :class="{
                          'bg-[#3bd671]': m.status === 'up',
                          'bg-[#df484a]': m.status === 'down',
                          'bg-[#9ca3af]': m.status === 'paused',
                        }"
                      />
                      {{ m.status === 'up' ? 'Operational' : m.status === 'down' ? 'Down' : 'Paused' }}
                    </span>
                  </div>
                </div>

                <UptimeBar90 :ratios="m.daily_ratios" />
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Overall Uptime -->
      <section class="mb-7">
        <h2 class="text-[18px] font-bold text-[#131a26] dark:text-white mb-3">Overall Uptime</h2>
        <div class="status-card p-5">
          <div
            class="grid grid-cols-2 sm:grid-cols-4 gap-4 sm:divide-x sm:divide-[#e5e5e5] dark:sm:divide-[#243044]"
          >
            <div class="sm:pr-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ overview?.overall_uptime.last_24_hours ?? '0.000%' }}
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 24 hours</div>
            </div>
            <div class="sm:px-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ overview?.overall_uptime.last_7_days ?? '0.000%' }}
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 7 days</div>
            </div>
            <div class="sm:px-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ overview?.overall_uptime.last_30_days ?? '0.000%' }}
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 30 days</div>
            </div>
            <div class="sm:pl-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ overview?.overall_uptime.last_90_days ?? '0.000%' }}
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 90 days</div>
            </div>
          </div>
        </div>
      </section>

      <!-- Overall Latency -->
      <section class="mb-7">
        <h2 class="text-[18px] font-bold text-[#131a26] dark:text-white mb-3">Overall Latency</h2>
        <div class="status-card p-5">
          <div
            class="grid grid-cols-2 sm:grid-cols-4 gap-4 sm:divide-x sm:divide-[#e5e5e5] dark:sm:divide-[#243044]"
          >
            <div class="sm:pr-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ overview?.overall_latency?.last_24_hours_ms ?? 0 }} ms
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 24 hours</div>
            </div>
            <div class="sm:px-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ overview?.overall_latency?.last_7_days_ms ?? 0 }} ms
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 7 days</div>
            </div>
            <div class="sm:px-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ overview?.overall_latency?.last_30_days_ms ?? 0 }} ms
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 30 days</div>
            </div>
            <div class="sm:pl-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ overview?.overall_latency?.last_90_days_ms ?? 0 }} ms
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 90 days</div>
            </div>
          </div>
        </div>
      </section>

      <!-- Status Updates (Last 7 days) -->
      <section id="announcements">
        <h2 class="text-[18px] font-bold text-[#131a26] dark:text-white mb-3">
          Status updates
          <small class="text-[#687790] dark:text-[#94a3b8] font-normal ml-1">Last 7 days</small>
        </h2>
        <div class="status-card p-6">
          <div
            v-if="!feed || (feed.announcements.length === 0 && feed.events.length === 0)"
            class="text-center text-[14px] text-[#687790] dark:text-[#94a3b8]"
          >
            There are no updates in the last 7 days.
            <RouterLink to="/history" class="text-[#26b859] hover:underline ml-1">
              Status update history
            </RouterLink>
          </div>
          <div v-else class="space-y-3">
            <div
              v-for="ev in feed.events.slice(0, 5)"
              :key="ev.id"
              class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-[#e5e5e5] dark:border-[#243044] last:border-b-0 last:pb-0 text-[14px]"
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
                <RouterLink
                  :to="`/server/${ev.monitor_id}`"
                  class="font-bold text-[#131a26] dark:text-white hover:underline"
                >
                  {{ ev.monitor_name }}
                </RouterLink>
                <span class="text-[#687790] dark:text-[#94a3b8]">— {{ ev.reason_short }}</span>
              </div>
              <span class="text-[12px] text-[#687790] dark:text-[#94a3b8]">{{ ev.date }}</span>
            </div>
            <div class="pt-2 text-center">
              <RouterLink to="/history" class="text-[14px] text-[#26b859] hover:underline">
                Status update history
              </RouterLink>
            </div>
          </div>
        </div>
      </section>
    </main>

    <StatusFooter />
  </div>
</template>

<style scoped>
@keyframes status-heartbeat {
  0% {
    transform: scale(1);
    opacity: 0.6;
  }
  20% {
    transform: scale(1.48);
    opacity: 0.25;
  }
  35% {
    transform: scale(1.12);
    opacity: 0.5;
  }
  58% {
    transform: scale(1.78);
    opacity: 0;
  }
  100% {
    transform: scale(1.78);
    opacity: 0;
  }
}

.heartbeat-slow {
  animation: status-heartbeat 2.2s cubic-bezier(0.24, 0, 0.38, 1) infinite;
}

.heartbeat-medium {
  animation: status-heartbeat 1.2s cubic-bezier(0.24, 0, 0.38, 1) infinite;
}

.heartbeat-fast {
  animation: status-heartbeat 0.65s cubic-bezier(0.24, 0, 0.38, 1) infinite;
}
</style>
