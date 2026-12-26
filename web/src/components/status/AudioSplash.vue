<script setup lang="ts">
import { Volume2, VolumeX } from 'lucide-vue-next'
import logoSvg from '@/assets/logo.svg'
import { useStatusStore } from '@/stores/statusStore'

const statusStore = useStatusStore()
</script>

<template>
  <div
    v-if="statusStore.alertSoundEnabled && !statusStore.soundUnlocked"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4"
  >
    <div
      class="w-full max-w-sm rounded-2xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] p-6 text-center shadow-2xl"
    >
      <img
        :src="logoSvg"
        alt="Lifetime Logo"
        class="w-14 h-14 mx-auto rounded-2xl shadow-md mb-4"
      />
      <h2 class="text-[19px] font-bold text-[#131a26] dark:text-white">
        Enable Live Audio Alerts
      </h2>
      <p class="mt-2 text-[13px] text-[#687790] dark:text-[#94a3b8]">
        Lifetime plays an instant alarm chime whenever any monitored server goes down. Click below
        to enable audio notifications for this session.
      </p>

      <div class="mt-5 space-y-2.5">
        <button
          type="button"
          class="w-full inline-flex items-center justify-center gap-2 rounded-xl bg-[#10b981] hover:bg-[#059669] text-white font-semibold py-2.5 px-4 text-[14px] transition-colors cursor-pointer"
          @click="statusStore.unlockAudio()"
        >
          <Volume2 class="w-4 h-4" />
          <span>Activate Sound &amp; Enter</span>
        </button>

        <button
          type="button"
          class="w-full inline-flex items-center justify-center gap-1.5 rounded-xl border border-[#e5e5e5] dark:border-[#243044] text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white py-2 px-4 text-[13px] transition-colors cursor-pointer"
          @click="statusStore.muteAndContinue()"
        >
          <VolumeX class="w-3.5 h-3.5" />
          <span>Mute &amp; Continue</span>
        </button>
      </div>
    </div>
  </div>
</template>
