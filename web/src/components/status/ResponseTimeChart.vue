<script setup lang="ts">
import { computed, ref } from 'vue'

interface Point {
  timestamp: string
  value_ms: number
  status?: string
}

interface Props {
  points: Point[]
}

const props = defineProps<Props>()
const hoveredIndex = ref<number | null>(null)

function pointColor(pt: Point): string {
  if (pt.status === 'down') return '#df484a'
  if (pt.value_ms > 500) return '#df484a'
  if (pt.value_ms > 200) return '#f59e0b'
  return '#3bd671'
}

const width = 900
const height = 180
const pad = 12

const maxVal = computed(() => {
  const m = Math.max(...props.points.map((p) => p.value_ms), 50)
  return Math.ceil(m * 1.15)
})

const coords = computed(() => {
  const pts = props.points
  if (pts.length === 0) return []
  const stepX = pts.length > 1 ? (width - pad * 2) / (pts.length - 1) : 0
  return pts.map((p, i) => {
    const x = pad + i * stepX
    const y = height - pad - (p.value_ms / maxVal.value) * (height - pad * 2)
    return { x, y, ...p }
  })
})

const hoveredPoint = computed(() =>
  hoveredIndex.value !== null ? (coords.value[hoveredIndex.value] ?? null) : null,
)

const tooltipStyle = computed(() => {
  const pt = hoveredPoint.value
  if (!pt) return {}
  const leftPct = Math.min(Math.max((pt.x / width) * 100, 12), 88)
  const topPct = Math.max((pt.y / height) * 100, 8)
  return {
    left: `${leftPct}%`,
    top: `${topPct}%`,
  }
})

const linePath = computed(() => {
  if (coords.value.length === 0) return ''
  return coords.value
    .map((c, idx) => `${idx === 0 ? 'M' : 'L'} ${c.x.toFixed(1)} ${c.y.toFixed(1)}`)
    .join(' ')
})

const areaPath = computed(() => {
  if (coords.value.length === 0) return ''
  const first = coords.value[0]!
  const last = coords.value[coords.value.length - 1]!
  return `${linePath.value} L ${last.x.toFixed(1)} ${height - pad} L ${first.x.toFixed(1)} ${height - pad} Z`
})
</script>

<template>
  <div class="relative w-full select-none">
    <div v-if="points.length === 0" class="py-10 text-center text-[13px] text-[#687790]">
      No response time data recorded yet.
    </div>
    <div v-else class="relative">
      <!-- Floating anchored tooltip -->
      <div
        v-if="hoveredPoint"
        :style="tooltipStyle"
        class="pointer-events-none absolute -translate-x-1/2 -translate-y-[calc(100%+12px)] z-30 whitespace-nowrap rounded-lg bg-[#131a26] dark:bg-[#0b0f17] border border-white/10 px-3 py-1.5 text-[12px] text-white shadow-lg"
      >
        <div class="text-white/75">{{ hoveredPoint.timestamp }}</div>
        <div class="font-bold" :style="{ color: pointColor(hoveredPoint) }">
          {{ hoveredPoint.status === 'down' ? 'Timeout (0 ms)' : `${hoveredPoint.value_ms} ms` }}
        </div>
        <div
          class="absolute left-1/2 top-full -translate-x-1/2 border-4 border-transparent border-t-[#131a26]"
        />
      </div>

      <svg
        :viewBox="`0 0 ${width} ${height}`"
        class="w-full h-44 overflow-visible"
        preserveAspectRatio="none"
        @mouseleave="hoveredIndex = null"
      >
        <defs>
          <linearGradient id="lifetime-rt-grad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#3bd671" stop-opacity="0.35" />
            <stop offset="100%" stop-color="#3bd671" stop-opacity="0.0" />
          </linearGradient>
        </defs>

        <line
          :x1="pad"
          :y1="height - pad"
          :x2="width - pad"
          :y2="height - pad"
          stroke="#e5e5e5"
          stroke-width="1"
        />
        <line
          :x1="pad"
          :y1="height / 2"
          :x2="width - pad"
          :y2="height / 2"
          stroke="#f0f2f5"
          stroke-dasharray="4 4"
          stroke-width="1"
        />

        <line
          v-if="hoveredPoint"
          :x1="hoveredPoint.x"
          :y1="pad"
          :x2="hoveredPoint.x"
          :y2="height - pad"
          stroke="#9fb0c7"
          stroke-dasharray="3 3"
          stroke-width="1"
        />

        <path :d="areaPath" fill="url(#lifetime-rt-grad)" />
        <path :d="linePath" fill="none" stroke="#3bd671" stroke-width="2.2" />

        <circle
          v-for="(c, i) in coords"
          :key="i"
          :cx="c.x"
          :cy="c.y"
          :r="hoveredIndex === i ? 6 : 3"
          :fill="pointColor(c)"
          stroke="#ffffff"
          stroke-width="1.5"
          class="cursor-pointer transition-all"
          @mouseenter="hoveredIndex = i"
          @click="hoveredIndex = hoveredIndex === i ? null : i"
        />
      </svg>

      <div class="mt-2 flex items-center justify-between text-[12px] text-[#687790]">
        <span>Hover or tap chart points to inspect latency</span>
        <span>Max scale: {{ maxVal }} ms</span>
      </div>
    </div>
  </div>
</template>
