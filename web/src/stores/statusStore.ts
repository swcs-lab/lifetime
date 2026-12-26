import { defineStore } from 'pinia'
import { ref } from 'vue'
import alarmSoundUrl from '@/assets/alarm.wav'

const SOUND_KEY = 'lifetime_alert_sound'

export const useStatusStore = defineStore('status', () => {
  const stored = typeof localStorage !== 'undefined' ? localStorage.getItem(SOUND_KEY) : null
  // Default to true (enabled) when not yet stored
  const alertSoundEnabled = ref(stored === null ? true : stored === 'true')
  const soundUnlocked = ref(false)
  const isFullscreen = ref(false)
  const countdown = ref(60)

  let audioEl: HTMLAudioElement | null = null
  let lastPlayedAt = 0

  function getAudio(): HTMLAudioElement | null {
    if (typeof window === 'undefined') return null
    if (!audioEl) {
      audioEl = new Audio(alarmSoundUrl)
      audioEl.preload = 'auto'
    }
    return audioEl
  }

  function persistSound(val: boolean) {
    alertSoundEnabled.value = val
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(SOUND_KEY, val ? 'true' : 'false')
    }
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
  }

  function toggleAlertSound() {
    const next = !alertSoundEnabled.value
    persistSound(next)
    if (next) {
      void unlockAudio()
    }
  }

  function playAlarm() {
    if (!alertSoundEnabled.value || !soundUnlocked.value) return
    const now = Date.now()
    if (now - lastPlayedAt < 15000) return
    lastPlayedAt = now
    const audio = getAudio()
    if (audio) {
      audio.currentTime = 0
      void audio.play().catch(() => {})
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
    soundUnlocked,
    isFullscreen,
    countdown,
    unlockAudio,
    muteAndContinue,
    toggleAlertSound,
    playAlarm,
    toggleFullscreen,
    resetCountdown,
    tickCountdown,
  }
})
