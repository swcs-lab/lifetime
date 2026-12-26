<script setup lang="ts">
defineOptions({ name: 'StatusDetailPage' })
import { useQuery } from '@pinia/colada'
import { ArrowLeft, Calendar as CalendarIcon } from 'lucide-vue-next'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import AudioSplash from '@/components/status/AudioSplash.vue'
import ResponseTimeChart from '@/components/status/ResponseTimeChart.vue'
import StatusFooter from '@/components/status/StatusFooter.vue'
import StatusHeader from '@/components/status/StatusHeader.vue'
import UptimeBar90 from '@/components/status/UptimeBar90.vue'
import YearSelect from '@/components/status/YearSelect.vue'
import { fetchMonitorDetail, type PublicEventItem } from '@/services/status.service'
import { useStatusStore } from '@/stores/statusStore'

const route = useRoute()
const statusStore = useStatusStore()
const monitorId = computed(() => String(route.params.id))

const eventPage = ref(1)
const selectedYear = ref(new Date().getUTCFullYear())
const loadedEvents = ref<PublicEventItem[]>([])

const { data: detail, isPending, refetch } = useQuery({
  key: () => ['public-monitor-detail', monitorId.value, selectedYear.value, eventPage.value],
  query: async () => {
    const res = await fetchMonitorDetail(monitorId.value, eventPage.value, 10, selectedYear.value)
    if (eventPage.value === 1) {
      loadedEvents.value = res.events
    } else {
      loadedEvents.value = [...loadedEvents.value, ...res.events]
    }
    return res
  },
})

watch(
  () => [
    detail.value?.monitor.status === 'down',
    statusStore.soundUnlocked,
    statusStore.alertSoundEnabled,
  ] as const,
  ([isDown]) => {
    statusStore.syncAlarmState(isDown)
  },
  { immediate: true },
)

let timer: number | undefined
onMounted(() => {
  statusStore.resetCountdown(60)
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

const formattedUpdated = computed(() => {
  if (!detail.value?.updated_at) return ''
  return new Date(detail.value.updated_at).toLocaleTimeString([], {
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
      :title="detail?.title ?? 'Lifetime Status'"
      subtitle="Service status"
      :last-updated="formattedUpdated"
      :countdown="statusStore.countdown"
      :show-countdown="true"
    />

    <main class="max-w-[980px] w-full mx-auto px-4 flex-1">
      <div class="mb-4">
        <RouterLink
          to="/"
          class="inline-flex items-center gap-1.5 text-[13px] font-medium text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          <span>Back to list</span>
        </RouterLink>
      </div>

      <!-- Detail Status Banner -->
      <section class="status-card p-6 mb-7 flex flex-wrap items-center justify-between gap-4">
        <div class="flex items-center gap-4">
          <span
            class="w-7 h-7 rounded-full inline-block shrink-0"
            :class="{
              'bg-[#3bd671] shadow-[0_0_0_6px_rgba(59,214,113,0.18)]':
                detail?.monitor.status === 'up',
              'bg-[#df484a] shadow-[0_0_0_6px_rgba(223,72,74,0.18)]':
                detail?.monitor.status === 'down',
              'bg-[#9ca3af]': !detail || detail.monitor.status === 'paused',
            }"
          />
          <div>
            <h2 class="text-[22px] font-bold text-[#131a26] dark:text-white m-0">
              {{ detail?.monitor.name ?? 'Loading...' }}
            </h2>
            <div class="text-[13px] text-[#687790] dark:text-[#94a3b8] mt-0.5">
              {{ detail?.monitor.check_interval_label }}
            </div>
          </div>
        </div>

        <div class="text-[14px] text-[#687790] dark:text-[#94a3b8] max-w-md sm:text-right">
          <template v-if="detail?.latest_downtime">
            Last downtime recorded on {{ detail.latest_downtime.recorded_at }}
            ({{ detail.latest_downtime.duration }}).
          </template>
          <template v-else> No downtime recorded. </template>
        </div>
      </section>

      <!-- Uptime 90 days -->
      <section class="mb-7">
        <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
          <h2 class="text-[18px] font-bold text-[#131a26] dark:text-white">
            Uptime
            <small class="text-[#687790] dark:text-[#94a3b8] font-normal ml-1">Last 90 days</small>
          </h2>
          <div class="flex items-center gap-3">
            <YearSelect v-model="selectedYear" />
            <RouterLink
              :to="`/server/${monitorId}/calendar`"
              class="inline-flex items-center gap-1.5 text-[14px] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white"
            >
              <CalendarIcon class="w-4 h-4" />
              <span>View full history</span>
            </RouterLink>
          </div>
        </div>

        <div class="status-card p-5">
          <div
            v-if="isPending && !detail"
            class="h-12 bg-[#f0f2f5] dark:bg-[#1e293b] rounded animate-pulse"
          />
          <UptimeBar90 v-else-if="detail" :ratios="detail.monitor.daily_ratios" />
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
                {{ detail?.overall_uptime.last_24_hours ?? '0.000%' }}
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 24 hours</div>
            </div>
            <div class="sm:px-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ detail?.overall_uptime.last_7_days ?? '0.000%' }}
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 7 days</div>
            </div>
            <div class="sm:px-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ detail?.overall_uptime.last_30_days ?? '0.000%' }}
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 30 days</div>
            </div>
            <div class="sm:pl-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ detail?.overall_uptime.last_90_days ?? '0.000%' }}
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Last 90 days</div>
            </div>
          </div>
        </div>
      </section>

      <!-- Response Time -->
      <section class="mb-7">
        <h2 class="text-[18px] font-bold text-[#131a26] dark:text-white mb-3">
          Response Time
          <small class="text-[#687790] dark:text-[#94a3b8] font-normal ml-1">Last 90 days</small>
        </h2>
        <div class="status-card p-5">
          <ResponseTimeChart :points="detail?.response_time.points ?? []" />

          <div
            class="grid grid-cols-1 sm:grid-cols-3 gap-4 sm:divide-x sm:divide-[#e5e5e5] dark:sm:divide-[#243044] mt-5 pt-4 border-t border-[#e5e5e5] dark:border-[#243044]"
          >
            <div class="sm:pr-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ detail?.response_time.avg_ms ?? 0 }} ms
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Avg. response time</div>
            </div>
            <div class="sm:px-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ detail?.response_time.max_ms ?? 0 }} ms
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Max. response time</div>
            </div>
            <div class="sm:pl-4">
              <div class="text-[18px] font-bold text-[#131a26] dark:text-white">
                {{ detail?.response_time.min_ms ?? 0 }} ms
              </div>
              <div class="text-[13px] text-[#687790] dark:text-[#94a3b8]">Min. response time</div>
            </div>
          </div>
        </div>
      </section>

      <!-- Recent Events -->
      <section id="logs">
        <h2 class="text-[18px] font-bold text-[#131a26] dark:text-white mb-3">Recent events</h2>
        <div class="status-card overflow-x-auto">
          <table class="w-full text-left border-collapse text-[14px]">
            <thead>
              <tr
                class="border-b border-[#e5e5e5] dark:border-[#243044] text-[#687790] dark:text-[#94a3b8] text-[12px] uppercase"
              >
                <th class="py-3 px-4 font-medium">Event</th>
                <th class="py-3 px-4 font-medium">Date-Time</th>
                <th class="py-3 px-4 font-medium">Reason</th>
                <th class="py-3 px-4 font-medium">Duration</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[#e5e5e5] dark:divide-[#243044]">
              <tr
                v-for="ev in loadedEvents"
                :key="ev.id"
                class="hover:bg-[#f8f9fb] dark:hover:bg-[#182130]"
              >
                <td class="py-3 px-4">
                  <span
                    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-[11px] font-bold uppercase"
                    :class="
                      ev.class === 'danger'
                        ? 'bg-[#df484a]/10 text-[#df484a]'
                        : 'bg-[#3bd671]/15 text-[#26b859]'
                    "
                  >
                    {{ ev.label }}
                  </span>
                </td>
                <td class="py-3 px-4 text-[#131a26] dark:text-white">{{ ev.date }}</td>
                <td class="py-3 px-4">
                  <span
                    v-if="ev.reason_code"
                    class="font-medium text-[#131a26] dark:text-white mr-1.5"
                  >
                    {{ ev.reason_code }}
                  </span>
                  <span class="text-[#687790] dark:text-[#94a3b8]">{{ ev.reason_short }}</span>
                </td>
                <td class="py-3 px-4 text-[#687790] dark:text-[#94a3b8]">{{ ev.duration }}</td>
              </tr>
              <tr v-if="loadedEvents.length === 0">
                <td colspan="4" class="py-8 text-center text-[#687790] dark:text-[#94a3b8]">
                  No events recorded.
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="mt-4 text-center">
          <button
            v-if="detail?.has_more_events"
            type="button"
            class="text-[14px] text-[#26b859] hover:underline cursor-pointer"
            @click="eventPage += 1"
          >
            Load more events
          </button>
          <em v-else class="text-[13px] text-[#687790] dark:text-[#94a3b8]">That's all folks!</em>
        </div>
      </section>
    </main>

    <StatusFooter />
  </div>
</template>
