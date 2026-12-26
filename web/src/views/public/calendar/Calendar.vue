<script setup lang="ts">
defineOptions({ name: 'StatusCalendarPage' })
import { useQuery } from '@pinia/colada'
import { ArrowLeft, ArrowRight } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import StatusFooter from '@/components/status/StatusFooter.vue'
import StatusHeader from '@/components/status/StatusHeader.vue'
import { fetchMonitorCalendar, type DailyRatio } from '@/services/status.service'

const route = useRoute()
const router = useRouter()
const monitorId = computed(() => String(route.params.id))

const monthOffset = ref(0)
const hoveredCellKey = ref<string | null>(null)

const { data: calendarData, isPending } = useQuery({
  key: () => ['public-monitor-calendar', monitorId.value],
  query: () => fetchMonitorCalendar(monitorId.value, 365),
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

const months = computed<MonthGrid[]>(() => {
  const list: MonthGrid[] = []
  const now = new Date()
  for (let i = 0; i < 3; i++) {
    const d = new Date(
      Date.UTC(now.getUTCFullYear(), now.getUTCMonth() - (monthOffset.value * 3 + i), 1),
    )
    const year = d.getUTCFullYear()
    const month = d.getUTCMonth()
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
    void router.push(`/${target.value}/calendar`)
  }
}

function cellColor(ratio?: DailyRatio): string {
  if (!ratio || ratio.label === 'none') return 'bg-[#f1f4f8] text-[#687790]'
  switch (ratio.color) {
    case 'green':
      return 'bg-[#3bd671] text-white'
    case 'orange':
      return 'bg-[#f59e0b] text-white'
    case 'red':
      return 'bg-[#df484a] text-white'
    default:
      return 'bg-[#f1f4f8] text-[#687790]'
  }
}
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <StatusHeader
      title="Lifetime Status"
      subtitle="Calendar View"
      back-label="Back to monitor"
      :back-to="`/${monitorId}`"
    />

    <main class="max-w-[980px] w-full mx-auto px-4 flex-1">
      <div class="mt-2 mb-5">
        <h2 class="text-[22px] font-bold text-[#131a26] mb-3">
          {{ calendarData?.monitor.name ?? 'Loading...' }}
        </h2>

        <div class="flex flex-wrap items-center justify-between gap-3">
          <select
            id="calendar-monitor-chooser"
            :value="monitorId"
            class="px-3 py-2 rounded-lg border border-[#e5e5e5] bg-white text-[14px] text-[#131a26] w-full sm:w-auto sm:min-w-[240px]"
            @change="onMonitorChange"
          >
            <option v-for="m in calendarData?.monitors" :key="m.id" :value="String(m.id)">
              {{ m.name }}
            </option>
          </select>

          <div class="flex items-center gap-2">
            <button
              type="button"
              class="p-2 rounded-lg border border-[#e5e5e5] bg-white hover:bg-[#f1f4f8] text-[#131a26] cursor-pointer"
              @click="monthOffset += 1"
            >
              <ArrowLeft class="w-4 h-4" />
            </button>
            <div
              class="px-3 py-1.5 rounded-lg border border-[#e5e5e5] bg-white text-[13px] font-medium text-[#131a26]"
            >
              3-Month Window
            </div>
            <button
              type="button"
              class="p-2 rounded-lg border border-[#e5e5e5] bg-white hover:bg-[#f1f4f8] text-[#131a26] disabled:opacity-40 cursor-pointer"
              :disabled="monthOffset === 0"
              @click="monthOffset = Math.max(0, monthOffset - 1)"
            >
              <ArrowRight class="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>

      <div v-if="isPending" class="status-card p-8 text-center text-[#687790]">
        Loading calendar...
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-3 gap-5">
        <div v-for="month in months" :key="month.key" class="status-card p-4">
          <h3 class="text-[15px] font-bold text-[#131a26] mb-3">{{ month.label }}</h3>
          <div class="grid grid-cols-7 gap-1 text-center text-[11px] text-[#687790] mb-1.5">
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
                class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1.5 z-30 whitespace-nowrap rounded-md bg-[#131a26] px-2.5 py-1 text-[11px] text-white shadow-lg"
              >
                <div class="font-semibold">{{ cell.ratio.date }}</div>
                <div class="text-white/85">
                  {{ cell.ratio.label === 'none' ? 'No data' : `${cell.ratio.ratio}% uptime` }}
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
