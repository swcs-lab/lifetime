<script setup lang="ts">
interface Props {
  overallStatus?: string
  total: number
  up: number
  down: number
  paused: number
}

withDefaults(defineProps<Props>(), {
  overallStatus: 'operational',
})
</script>

<template>
  <div
    id="floating-stats"
    class="hidden md:flex fixed bottom-5 right-5 z-40 bg-white border border-[#e5e5e5] rounded-full px-4 py-2 shadow-md items-center gap-3 text-[13px] text-[#131a26]"
  >
    <span
      class="w-2.5 h-2.5 rounded-full inline-block shrink-0"
      :class="{
        'bg-[#3bd671]': overallStatus === 'operational',
        'bg-[#f59e0b]': overallStatus === 'degraded',
        'bg-[#df484a]': overallStatus === 'down',
        'bg-[#9ca3af]': overallStatus === 'paused',
      }"
    />
    <span>Total <strong class="font-bold">{{ total }}</strong></span>
    <span>Up <strong class="font-bold text-[#26b859]">{{ up }}</strong></span>
    <span>Down <strong class="font-bold text-[#df484a]">{{ down }}</strong></span>
    <span>Paused <strong class="font-bold text-[#687790]">{{ paused }}</strong></span>
  </div>
</template>
