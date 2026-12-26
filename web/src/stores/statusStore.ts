import { defineStore } from 'pinia'
import { ref } from 'vue'
import alarmSoundUrl from '@/assets/red-siren-alert.mp3'

const SOUND_KEY = 'lifetime_alert_sound'

export const useStatusStore = defineStore('status', () => {
  const stored = typeof localStorage !== 'undefined' ? localStorage.getItem(SOUND_KEY) : null
  // Default to true (enabled) when not yet stored
  const alertSoundEnabled = ref(stored === null ? true : stored === 'true')
  const soundUnlocked = ref(false)
  const isFullscreen = ref(false)
  const REFRESH_INTERVAL_SECONDS = 10
  const countdown = ref(REFRESH_INTERVAL_SECONDS)

  let audioEl: HTMLAudioElement | null = null

  function getAudio(): HTMLAudioElement | null {
    if (typeof window === 'undefined') return null
    if (!audioEl) {
      audioEl = new Audio(alarmSoundUrl)
      audioEl.preload = 'auto'
      audioEl.loop = true
    }
    return audioEl
  }

  function persistSound(val: boolean) {
    alertSoundEnabled.value = val
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(SOUND_KEY, val ? 'true' : 'false')
    }
  }

  function stopAlarm() {
    if (!audioEl) return
    audioEl.pause()
    audioEl.currentTime = 0
  }

  async function unlockAudio() {
    const audio = getAudio()
    if (audio) {
      try {
        audio.muted = true
        await audio.play()
        audio.pause()
        audio.currentTime = 0
        audio.muted = false
      } catch {
        // ignore if blocked
      }
    }
    soundUnlocked.value = true
    persistSound(true)
  }

  function muteAndContinue() {
    persistSound(false)
    soundUnlocked.value = true
    stopAlarm()
  }

  function toggleAlertSound() {
    const next = !alertSoundEnabled.value
    persistSound(next)
    if (next) {
      void unlockAudio()
    } else {
      stopAlarm()
    }
  }

  function syncAlarmState(hasDown: boolean) {
    if (hasDown && alertSoundEnabled.value && soundUnlocked.value) {
      const audio = getAudio()
      if (audio && audio.paused) {
        audio.currentTime = 0
        void audio.play().catch(() => {})
      }
    } else {
      stopAlarm()
    }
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

  function resetCountdown(seconds = REFRESH_INTERVAL_SECONDS) {
    countdown.value = seconds
  }

  function tickCountdown(): boolean {
    if (countdown.value <= 1) {
      countdown.value = REFRESH_INTERVAL_SECONDS
      return true
    }
    countdown.value -= 1
    return false
  }

  return {
    alertSoundEnabled,
    soundUnlocked,
    isFullscreen,
    countdown,
    unlockAudio,
    muteAndContinue,
    toggleAlertSound,
    syncAlarmState,
    stopAlarm,
    toggleFullscreen,
    resetCountdown,
    tickCountdown,
  }
})
