<script setup lang="ts">
import { computed, ref } from 'vue'
import type { DailyRatio } from '@/services/status.service'

interface Props {
  ratios: DailyRatio[]
}

const props = defineProps<Props>()

const hoveredIdx = ref<number | null>(null)

const hovered = computed(() =>
  hoveredIdx.value !== null ? (props.ratios[hoveredIdx.value] ?? null) : null,
)

const tooltipStyle = computed(() => {
  if (hoveredIdx.value === null || props.ratios.length === 0) return {}
  const pct = ((hoveredIdx.value + 0.5) / props.ratios.length) * 100
  const clamped = Math.min(Math.max(pct, 12), 88)
  return { left: `${clamped}%` }
})

function barColor(color: string): string {
  switch (color) {
    case 'green':
      return 'bg-[#3bd671] hover:bg-[#26b859]'
    case 'lime':
      return 'bg-[#84cc16] hover:bg-[#65a30d]'
    case 'orange':
      return 'bg-[#f59e0b] hover:bg-[#d97706]'
    case 'deep-orange':
      return 'bg-[#f97316] hover:bg-[#ea580c]'
    case 'red':
      return 'bg-[#df484a] hover:bg-[#d02427]'
    default:
      return 'bg-[#e5e5e5] dark:bg-[#243044] hover:bg-[#cfd4dc] dark:hover:bg-[#334155]'
  }
}

function statusText(item: DailyRatio): string {
  if (item.label === 'none') return 'No data'
  if (item.color === 'red') return 'Outage'
  if (item.color === 'deep-orange') return 'Partial Outage'
  if (item.color === 'orange') return 'Degraded'
  if (item.color === 'lime') return 'Minor Dip'
  return 'Operational'
}
</script>

<template>
  <div class="relative select-none">
    <!-- Floating anchored tooltip -->
    <div
      v-if="hovered"
      :style="tooltipStyle"
      class="pointer-events-none absolute -top-2 -translate-x-1/2 -translate-y-full z-30 whitespace-nowrap rounded-lg bg-[#131a26] dark:bg-[#0b0f17] border border-white/10 px-3 py-1.5 text-[12px] text-white shadow-lg"
    >
      <div class="font-semibold">{{ hovered.date }}</div>
      <div class="flex items-center gap-1.5 text-white/85">
        <span
          class="inline-block w-2 h-2 rounded-full"
          :class="{
            'bg-[#3bd671]': hovered.color === 'green',
            'bg-[#84cc16]': hovered.color === 'lime',
            'bg-[#f59e0b]': hovered.color === 'orange',
            'bg-[#f97316]': hovered.color === 'deep-orange',
            'bg-[#df484a]': hovered.color === 'red',
            'bg-[#9ca3af]': hovered.label === 'none',
          }"
        />
        <span>{{ statusText(hovered) }}</span>
        <span v-if="hovered.label !== 'none'" class="font-bold text-white">
          ({{ hovered.ratio }}% · {{ hovered.avg_latency_ms }} ms)
        </span>
      </div>
      <div
        class="absolute left-1/2 top-full -translate-x-1/2 border-4 border-transparent border-t-[#131a26] dark:border-t-[#0b0f17]"
      />
    </div>

    <div class="flex items-center gap-[2px] h-8 w-full" @mouseleave="hoveredIdx = null">
      <button
        v-for="(item, idx) in ratios"
        :key="item.date"
        type="button"
        :aria-label="`${item.date}: ${item.ratio}%`"
        class="flex-1 h-full rounded-[2px] transition-all cursor-pointer focus:outline-none"
        :class="[barColor(item.color), hoveredIdx === idx ? 'scale-y-110 ring-1 ring-[#131a26]/30 dark:ring-white/40' : '']"
        @mouseenter="hoveredIdx = idx"
        @click="hoveredIdx = hoveredIdx === idx ? null : idx"
      />
    </div>

    <div class="mt-1.5 flex items-center justify-between text-[12px] text-[#687790] dark:text-[#94a3b8]">
      <span>90 days ago</span>
      <span>Today</span>
    </div>
  </div>
</template>
