<script setup lang="ts">
import { Activity, Bell, BellOff, Maximize2, Minimize2 } from 'lucide-vue-next'
import { useStatusStore } from '@/stores/statusStore'

interface Props {
  simple?: boolean
}

withDefaults(defineProps<Props>(), {
  simple: false,
})

const statusStore = useStatusStore()
</script>

<template>
  <footer
    id="main-footer"
    class="max-w-[980px] w-full mx-auto px-4 mt-14 mb-10 pt-6 border-t border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] flex flex-wrap items-center justify-between gap-4"
  >
    <div v-if="!simple" class="hidden sm:flex items-center gap-4">
      <button
        type="button"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md hover:bg-white dark:hover:bg-[#1e293b] hover:text-[#131a26] dark:hover:text-white transition-colors cursor-pointer"
        @click="statusStore.toggleFullscreen()"
      >
        <Minimize2 v-if="statusStore.isFullscreen" class="w-4 h-4" />
        <Maximize2 v-else class="w-4 h-4" />
        <span>{{ statusStore.isFullscreen ? 'Exit fullscreen' : 'Fullscreen' }}</span>
      </button>

      <button
        type="button"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md hover:bg-white dark:hover:bg-[#1e293b] hover:text-[#131a26] dark:hover:text-white transition-colors cursor-pointer"
        @click="statusStore.toggleAlertSound()"
      >
        <Bell v-if="statusStore.alertSoundEnabled" class="w-4 h-4 text-[#10b981]" />
        <BellOff v-else class="w-4 h-4" />
        <span>Sound {{ statusStore.alertSoundEnabled ? 'on' : 'off' }}</span>
      </button>
    </div>

    <div class="flex flex-wrap items-center gap-2 ml-auto text-[12px] sm:text-[13px]">
      <span class="inline-flex items-center gap-1.5 text-[#131a26] dark:text-white font-semibold">
        <Activity class="w-3.5 h-3.5 text-[#10b981]" />
        Lifetime
      </span>
      <span>·</span>
      <span>SWCS Foundation</span>
      <span class="hidden sm:inline">·</span>
      <span class="hidden sm:inline text-[#687790] dark:text-[#94a3b8]">Self-Hosted Uptime Monitor</span>
    </div>
  </footer>
</template>
