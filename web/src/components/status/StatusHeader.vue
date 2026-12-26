<script setup lang="ts">
import { ArrowLeft, LayoutDashboard, LogIn, RefreshCw } from 'lucide-vue-next'
import { computed } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import logoSvg from '@/assets/logo.svg'
import { useAuthStore } from '@/stores/authStore'

interface Props {
  title?: string
  subtitle?: string
  backLabel?: string
  backTo?: string
  lastUpdated?: string
  countdown?: number
  showCountdown?: boolean
}

withDefaults(defineProps<Props>(), {
  title: 'Lifetime Status',
  subtitle: '',
  backLabel: '',
  backTo: '/',
  lastUpdated: '',
  countdown: 60,
  showCountdown: false,
})

const route = useRoute()
const authStore = useAuthStore()
const isLoggedIn = computed(() => authStore.isAuthenticated && !authStore.mustChangePassword)
</script>

<template>
  <header
    id="main-header"
    class="sticky top-0 z-30 border-b border-[#e5e5e5] bg-white/95 backdrop-blur mb-7"
  >
    <div class="max-w-[980px] mx-auto px-4 py-3.5 flex flex-wrap items-center justify-between gap-3">
      <!-- Brand + optional back -->
      <div class="flex items-center gap-3 min-w-0">
        <RouterLink to="/" class="flex items-center gap-2.5 group min-w-0">
          <img
            :src="logoSvg"
            alt="Lifetime Logo"
            class="w-9 h-9 rounded-xl object-cover shadow-sm shrink-0"
          />
          <div class="min-w-0">
            <h1 class="text-[17px] sm:text-[19px] font-bold tracking-tight text-[#131a26] truncate">
              {{ title }}
            </h1>
            <p class="text-[11px] text-[#687790] leading-none mt-0.5">
              SWCS Foundation · Real-Time Monitoring
            </p>
          </div>
        </RouterLink>
      </div>

      <!-- Navigation & Live Refresh Pill -->
      <div class="flex flex-wrap items-center gap-2 sm:gap-3">
        <nav class="flex items-center gap-1 text-[13px] font-medium">
          <RouterLink
            v-if="backLabel"
            :to="backTo"
            class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-[#687790] hover:text-[#131a26] hover:bg-[#f1f4f8] transition-colors"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            <span>{{ backLabel }}</span>
          </RouterLink>
          <RouterLink
            v-else
            to="/"
            class="px-2.5 py-1.5 rounded-lg transition-colors"
            :class="
              route.path === '/'
                ? 'bg-[#131a26] text-white'
                : 'text-[#687790] hover:text-[#131a26] hover:bg-[#f1f4f8]'
            "
          >
            Status
          </RouterLink>

          <RouterLink
            to="/history"
            class="px-2.5 py-1.5 rounded-lg transition-colors"
            :class="
              route.path === '/history'
                ? 'bg-[#131a26] text-white'
                : 'text-[#687790] hover:text-[#131a26] hover:bg-[#f1f4f8]'
            "
          >
            History
          </RouterLink>

          <RouterLink
            :to="isLoggedIn ? '/app/dashboard' : '/login'"
            class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-[#687790] hover:text-[#131a26] hover:bg-[#f1f4f8] transition-colors"
          >
            <LayoutDashboard v-if="isLoggedIn" class="w-3.5 h-3.5" />
            <LogIn v-else class="w-3.5 h-3.5" />
            <span>{{ isLoggedIn ? 'Admin' : 'Login' }}</span>
          </RouterLink>
        </nav>

        <div
          v-if="showCountdown"
          class="hidden sm:inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-[#f1f4f8] text-[12px] text-[#687790]"
        >
          <RefreshCw class="w-3 h-3 text-[#10b981]" />
          <span>{{ lastUpdated || 'just now' }} · {{ countdown }}s</span>
        </div>
        <div
          v-else-if="subtitle"
          class="hidden sm:inline-flex items-center px-2.5 py-1 rounded-full bg-[#f1f4f8] text-[12px] font-medium text-[#687790]"
        >
          {{ subtitle }}
        </div>
      </div>
    </div>
  </header>
</template>
