<script setup lang="ts">
defineOptions({ name: 'StatusCalendarPage' })
import { useQuery } from '@pinia/colada'
import { ArrowLeft, ArrowRight, ChevronDown } from 'lucide-vue-next'
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import AudioSplash from '@/components/status/AudioSplash.vue'
import StatusFooter from '@/components/status/StatusFooter.vue'
import StatusHeader from '@/components/status/StatusHeader.vue'
import YearSelect from '@/components/status/YearSelect.vue'
import { fetchMonitorCalendar, type DailyRatio } from '@/services/status.service'

const route = useRoute()
const router = useRouter()
const monitorId = computed(() => String(route.params.id))

const monthOffset = ref(0)
const selectedYear = ref(new Date().getUTCFullYear())
const hoveredCellKey = ref<string | null>(null)

watch(selectedYear, () => {
  monthOffset.value = 0
})

const maxMonthForYear = computed(() => {
  const now = new Date()
  return selectedYear.value < now.getUTCFullYear() ? 11 : Math.max(2, now.getUTCMonth())
})

const endMonth = computed(() => Math.max(2, maxMonthForYear.value - monthOffset.value * 3))
const canGoPrev = computed(() => endMonth.value > 2)

const { data: calendarData, isPending } = useQuery({
  key: () => ['public-monitor-calendar', monitorId.value, selectedYear.value],
  query: () => fetchMonitorCalendar(monitorId.value, 365, selectedYear.value),
})

interface MonthGrid {
  key: string
  label: string
  cells: Array<{ day: number; ratio?: DailyRatio }>
}

const ratioMap = computed(() => {
  const map = new Map<string, DailyRatio>()
  for (const item of calendarData.value?.daily_ratios ?? []) {
    map.set(item.date, item)
  }
  return map
})

// Chronological left-to-right order within the selected year only (Jan .. Dec)
const months = computed<MonthGrid[]>(() => {
  const list: MonthGrid[] = []
  const year = selectedYear.value
  const end = endMonth.value
  for (let i = 2; i >= 0; i--) {
    const month = end - i
    const d = new Date(Date.UTC(year, month, 1))
    const daysInMonth = new Date(Date.UTC(year, month + 1, 0)).getUTCDate()
    const firstWeekday = d.getUTCDay()
    const cells: Array<{ day: number; ratio?: DailyRatio }> = []

    for (let b = 0; b < firstWeekday; b++) {
      cells.push({ day: 0 })
    }
    for (let day = 1; day <= daysInMonth; day++) {
      const iso = `${year}-${String(month + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`
      cells.push({ day, ratio: ratioMap.value.get(iso) })
    }
    list.push({
      key: `${year}-${month}`,
      label: d.toLocaleDateString('en-US', { month: 'long', year: 'numeric', timeZone: 'UTC' }),
      cells,
    })
  }
  return list
})

function onMonitorChange(event: Event) {
  const target = event.target as HTMLSelectElement
  if (target.value) {
    void router.push(`/server/${target.value}/calendar`)
  }
}

function cellColor(ratio?: DailyRatio): string {
  if (!ratio || ratio.label === 'none') {
    return 'bg-[#f1f4f8] dark:bg-[#1e293b] text-[#687790] dark:text-[#94a3b8]'
  }
  switch (ratio.color) {
    case 'green':
      return 'bg-[#3bd671] text-white'
    case 'lime':
      return 'bg-[#84cc16] text-white'
    case 'orange':
      return 'bg-[#f59e0b] text-white'
    case 'deep-orange':
      return 'bg-[#f97316] text-white'
    case 'red':
      return 'bg-[#df484a] text-white'
    default:
      return 'bg-[#f1f4f8] dark:bg-[#1e293b] text-[#687790] dark:text-[#94a3b8]'
  }
}
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <AudioSplash />
    <StatusHeader title="Lifetime Status" subtitle="Calendar View" />

    <main class="max-w-[980px] w-full mx-auto px-4 flex-1">
      <div class="mb-4">
        <RouterLink
          :to="`/server/${monitorId}`"
          class="inline-flex items-center gap-1.5 text-[13px] font-medium text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          <span>Back to monitor</span>
        </RouterLink>
      </div>

      <div class="mb-5">
        <h2 class="text-[22px] font-bold text-[#131a26] dark:text-white mb-3">
          {{ calendarData?.monitor.name ?? 'Loading...' }}
        </h2>

        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="relative w-full sm:w-auto sm:min-w-[240px]">
            <select
              id="calendar-monitor-chooser"
              :value="monitorId"
              class="appearance-none w-full pl-3.5 pr-9 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] text-[14px] text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none cursor-pointer"
              @change="onMonitorChange"
            >
              <option
                v-for="m in calendarData?.monitors"
                :key="m.id"
                :value="m.uuid || String(m.id)"
              >
                {{ m.name }}
              </option>
            </select>
            <ChevronDown
              class="w-4 h-4 text-[#687790] dark:text-[#94a3b8] pointer-events-none absolute right-3 top-1/2 -translate-y-1/2"
            />
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <YearSelect v-model="selectedYear" />
            <button
              type="button"
              class="p-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] text-[#131a26] dark:text-white disabled:opacity-40 cursor-pointer"
              :disabled="!canGoPrev"
              @click="monthOffset += 1"
            >
              <ArrowLeft class="w-4 h-4" />
            </button>
            <div
              class="px-3 py-1.5 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] text-[13px] font-medium text-[#131a26] dark:text-white"
            >
              3-Month Window
            </div>
            <button
              type="button"
              class="p-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] text-[#131a26] dark:text-white disabled:opacity-40 cursor-pointer"
              :disabled="monthOffset === 0"
              @click="monthOffset = Math.max(0, monthOffset - 1)"
            >
              <ArrowRight class="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>

      <div v-if="isPending" class="status-card p-8 text-center text-[#687790] dark:text-[#94a3b8]">
        Loading calendar...
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-3 gap-5">
        <div v-for="month in months" :key="month.key" class="status-card p-4">
          <h3 class="text-[15px] font-bold text-[#131a26] dark:text-white mb-3">
            {{ month.label }}
          </h3>
          <div
            class="grid grid-cols-7 gap-1 text-center text-[11px] text-[#687790] dark:text-[#94a3b8] mb-1.5"
          >
            <span>Su</span><span>Mo</span><span>Tu</span><span>We</span><span>Th</span><span>Fr</span><span>Sa</span>
          </div>
          <div class="grid grid-cols-7 gap-1">
            <div
              v-for="(cell, idx) in month.cells"
              :key="idx"
              class="relative"
              @mouseleave="hoveredCellKey = null"
            >
              <div
                v-if="cell.day > 0 && hoveredCellKey === `${month.key}-${idx}` && cell.ratio"
                class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-30 whitespace-nowrap rounded-md bg-[#131a26] dark:bg-[#0b0f17] border border-white/10 px-2.5 py-1 text-[11px] text-white shadow-lg"
              >
                <div class="font-semibold">{{ cell.ratio.date }}</div>
                <div class="text-white/85">
                  {{
                    cell.ratio.label === 'none'
                      ? 'No data'
                      : `${cell.ratio.ratio}% · ${cell.ratio.avg_latency_ms} ms`
                  }}
                </div>
              </div>

              <button
                v-if="cell.day > 0"
                type="button"
                class="w-full h-8 rounded flex items-center justify-center text-[12px] font-medium transition-transform cursor-pointer hover:scale-105"
                :class="cellColor(cell.ratio)"
                @mouseenter="hoveredCellKey = `${month.key}-${idx}`"
                @click="
                  hoveredCellKey =
                    hoveredCellKey === `${month.key}-${idx}` ? null : `${month.key}-${idx}`
                "
              >
                {{ cell.day }}
              </button>
              <div v-else class="h-8" />
            </div>
          </div>
        </div>
      </div>
    </main>

    <StatusFooter :simple="true" />
  </div>
</template>
