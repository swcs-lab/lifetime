import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useStatusStore = defineStore('status', () => {
  const alertSoundEnabled = ref(false)
  const isFullscreen = ref(false)
  const countdown = ref(60)

  function toggleAlertSound() {
    alertSoundEnabled.value = !alertSoundEnabled.value
  }

  async function toggleFullscreen() {
    if (typeof document === 'undefined') return
    if (!document.fullscreenElement) {
      await document.documentElement.requestFullscreen()
      isFullscreen.value = true
    } else {
      await document.exitFullscreen()
      isFullscreen.value = false
    }
  }

  function resetCountdown(seconds = 60) {
    countdown.value = seconds
  }

  function tickCountdown(): boolean {
    if (countdown.value <= 1) {
      countdown.value = 60
      return true
    }
    countdown.value -= 1
    return false
  }

  return {
    alertSoundEnabled,
    isFullscreen,
    countdown,
    toggleAlertSound,
    toggleFullscreen,
    resetCountdown,
    tickCountdown,
  }
})
