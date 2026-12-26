<script setup lang="ts">
import { LayoutDashboard, LogIn, Moon, RefreshCw, Sun } from 'lucide-vue-next'
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import logoSvg from '@/assets/logo.svg'
import { fetchAppVersion } from '@/services/status.service'
import { useAuthStore } from '@/stores/authStore'
import { useThemeStore } from '@/stores/themeStore'

interface Props {
  title?: string
  subtitle?: string
  lastUpdated?: string
  countdown?: number
  showCountdown?: boolean
}

withDefaults(defineProps<Props>(), {
  title: 'Lifetime Status',
  subtitle: '',
  lastUpdated: '',
  countdown: 10,
  showCountdown: false,
})

const route = useRoute()
const authStore = useAuthStore()
const themeStore = useThemeStore()
const isLoggedIn = computed(() => authStore.isAuthenticated && !authStore.mustChangePassword)
const appVersion = ref('')

onMounted(async () => {
  appVersion.value = await fetchAppVersion()
})
</script>

<template>
  <header
    id="main-header"
    class="sticky top-0 z-30 border-b border-[#e5e5e5] dark:border-[#243044] bg-white/95 dark:bg-[#131a26]/95 backdrop-blur mb-7"
  >
    <div class="max-w-[980px] mx-auto px-4 py-3.5 flex flex-wrap items-center justify-between gap-3">
      <!-- Brand -->
      <div class="flex items-center gap-3 min-w-0">
        <RouterLink to="/" class="flex items-center gap-2.5 group min-w-0">
          <img
            :src="logoSvg"
            alt="Lifetime Logo"
            class="w-9 h-9 rounded-xl object-cover shadow-sm shrink-0"
          />
          <div class="min-w-0">
            <div class="flex items-center gap-2 min-w-0">
              <h1
                class="text-[17px] sm:text-[19px] font-bold tracking-tight text-[#131a26] dark:text-white truncate"
              >
                {{ title }}
              </h1>
              <span
                v-if="appVersion"
                class="inline-flex items-center px-1.5 py-0.5 rounded-md bg-[#10b981]/10 border border-[#10b981]/25 text-[11px] font-semibold text-[#059669] dark:text-[#34d399] shrink-0"
              >
                {{ appVersion }}
              </span>
            </div>
            <p class="text-[11px] text-[#687790] dark:text-[#94a3b8] leading-none mt-0.5">
              SWCS Foundation · Real-Time Monitoring
            </p>
          </div>
        </RouterLink>
      </div>

      <!-- Navigation, Refresh Pill & Top-Right Dark Mode Toggle -->
      <div class="flex flex-wrap items-center gap-2 sm:gap-2.5">
        <nav class="flex items-center gap-1 text-[13px] font-medium">
          <RouterLink
            to="/"
            class="px-2.5 py-1.5 rounded-lg transition-colors"
            :class="
              route.path === '/'
                ? 'bg-[#131a26] dark:bg-[#10b981] text-white'
                : 'text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b]'
            "
          >
            Status
          </RouterLink>

          <RouterLink
            to="/history"
            class="px-2.5 py-1.5 rounded-lg transition-colors"
            :class="
              route.path === '/history'
                ? 'bg-[#131a26] dark:bg-[#10b981] text-white'
                : 'text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b]'
            "
          >
            History
          </RouterLink>

          <RouterLink
            :to="isLoggedIn ? '/app/dashboard' : '/login'"
            class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] transition-colors"
          >
            <LayoutDashboard v-if="isLoggedIn" class="w-3.5 h-3.5" />
            <LogIn v-else class="w-3.5 h-3.5" />
            <span>{{ isLoggedIn ? 'Admin' : 'Login' }}</span>
          </RouterLink>
        </nav>

        <div
          v-if="showCountdown"
          class="hidden sm:inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-[#f1f4f8] dark:bg-[#1e293b] text-[12px] text-[#687790] dark:text-[#94a3b8]"
        >
          <RefreshCw class="w-3 h-3 text-[#10b981]" />
          <span>{{ lastUpdated || 'just now' }} · {{ countdown }}s</span>
        </div>
        <div
          v-else-if="subtitle"
          class="hidden sm:inline-flex items-center px-2.5 py-1 rounded-full bg-[#f1f4f8] dark:bg-[#1e293b] text-[12px] font-medium text-[#687790] dark:text-[#94a3b8]"
        >
          {{ subtitle }}
        </div>

        <button
          type="button"
          :title="themeStore.isDark ? 'Switch to Light Mode' : 'Switch to Dark Mode'"
          class="p-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#1e293b] text-[#687790] dark:text-[#e2e8f0] hover:text-[#131a26] dark:hover:text-white transition-colors cursor-pointer"
          @click="themeStore.toggleDark()"
        >
          <Sun v-if="themeStore.isDark" class="w-4 h-4 text-[#f59e0b]" />
          <Moon v-else class="w-4 h-4" />
        </button>
      </div>
    </div>
  </header>
</template>
