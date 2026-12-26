<script setup lang="ts">
defineOptions({ name: 'AppAdminLayout' })
import {
  BarChart3,
  Bell,
  Database,
  ExternalLink,
  FileText,
  KeyRound,
  LayoutDashboard,
  LogOut,
  Menu,
  Moon,
  Server,
  Settings,
  Sun,
  X,
} from 'lucide-vue-next'
import { onMounted, ref } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import logoSvg from '@/assets/logo.svg'
import { fetchAppVersion } from '@/services/status.service'
import { useAuthStore } from '@/stores/authStore'
import { useThemeStore } from '@/stores/themeStore'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const themeStore = useThemeStore()

const mobileOpen = ref(false)
const appVersion = ref('')

onMounted(async () => {
  appVersion.value = await fetchAppVersion()
})

const navItems = [
  { label: 'Dashboard', to: '/app/dashboard', icon: LayoutDashboard },
  { label: 'Analytics', to: '/app/analytics', icon: BarChart3 },
  { label: 'Servers', to: '/app/servers', icon: Server },
  { label: 'API Keys', to: '/app/api-keys', icon: KeyRound },
  { label: 'Reports', to: '/app/reports', icon: FileText },
  { label: 'Notifications', to: '/app/notifications', icon: Bell },
  { label: 'Backup', to: '/app/backup', icon: Database },
]

function isActive(path: string): boolean {
  return route.path === path || route.path.startsWith(`${path}/`)
}

function handleLogout() {
  authStore.logout()
  void router.push('/login')
}
</script>

<template>
  <div
    class="min-h-screen bg-[#f8f9fb] dark:bg-[#0b0f17] text-[#131a26] dark:text-[#f1f5f9] flex flex-col lg:flex-row"
  >
    <!-- Mobile Top Bar -->
    <header
      class="lg:hidden sticky top-0 z-30 bg-white dark:bg-[#131a26] border-b border-[#e5e5e5] dark:border-[#243044] px-4 py-3 flex items-center justify-between"
    >
      <RouterLink to="/app/dashboard" class="flex items-center gap-2">
        <img :src="logoSvg" alt="Lifetime Logo" class="w-8 h-8 rounded-lg object-cover" />
        <span class="font-bold text-[16px]">Lifetime</span>
      </RouterLink>

      <div class="flex items-center gap-2">
        <button
          type="button"
          :title="themeStore.isDark ? 'Switch to Light Mode' : 'Switch to Dark Mode'"
          class="p-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#1e293b] text-[#687790] dark:text-[#e2e8f0] cursor-pointer"
          @click="themeStore.toggleDark()"
        >
          <Sun v-if="themeStore.isDark" class="w-4 h-4 text-[#f59e0b]" />
          <Moon v-else class="w-4 h-4" />
        </button>

        <button
          type="button"
          aria-label="Open menu"
          class="p-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[#131a26] dark:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] cursor-pointer"
          @click="mobileOpen = true"
        >
          <Menu class="w-5 h-5" />
        </button>
      </div>
    </header>

    <!-- Mobile Backdrop -->
    <div
      v-if="mobileOpen"
      class="fixed inset-0 z-40 bg-black/40 lg:hidden"
      @click="mobileOpen = false"
    />

    <!-- Sidebar -->
    <aside
      class="fixed lg:sticky top-0 left-0 z-50 h-screen w-64 bg-white dark:bg-[#131a26] border-r border-[#e5e5e5] dark:border-[#243044] flex flex-col transition-transform duration-200 lg:translate-x-0 shrink-0"
      :class="mobileOpen ? 'translate-x-0' : '-translate-x-full'"
    >
      <div
        class="px-5 py-4 border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between"
      >
        <RouterLink to="/app/dashboard" class="flex items-center gap-2.5" @click="mobileOpen = false">
          <img
            :src="logoSvg"
            alt="Lifetime Logo"
            class="w-8 h-8 rounded-lg object-cover shadow-sm"
          />
          <div>
            <div class="flex items-center gap-1.5">
              <span class="font-bold text-[16px] leading-tight dark:text-white">Lifetime</span>
              <span
                v-if="appVersion"
                class="inline-flex items-center px-1.5 py-0.5 rounded bg-[#10b981]/10 border border-[#10b981]/25 text-[10px] font-semibold text-[#059669] dark:text-[#34d399]"
              >
                {{ appVersion }}
              </span>
            </div>
            <div class="text-[11px] text-[#687790] dark:text-[#94a3b8]">SWCS Foundation</div>
          </div>
        </RouterLink>

        <button
          type="button"
          aria-label="Close menu"
          class="lg:hidden p-1.5 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
          @click="mobileOpen = false"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <nav class="flex-1 p-3 space-y-1 overflow-y-auto">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-3 px-3 py-2.5 rounded-lg text-[14px] font-medium transition-colors"
          :class="
            isActive(item.to)
              ? 'bg-[#131a26] dark:bg-[#10b981] text-white'
              : 'text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b]'
          "
          @click="mobileOpen = false"
        >
          <component :is="item.icon" class="w-4 h-4 shrink-0" />
          <span>{{ item.label }}</span>
        </RouterLink>
      </nav>

      <div class="p-3 border-t border-[#e5e5e5] dark:border-[#243044] space-y-1">
        <RouterLink
          to="/app/settings"
          class="flex items-center gap-3 px-3 py-2 rounded-lg text-[13px] font-medium transition-colors"
          :class="
            isActive('/app/settings')
              ? 'bg-[#131a26] dark:bg-[#10b981] text-white'
              : 'text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b]'
          "
          @click="mobileOpen = false"
        >
          <Settings class="w-4 h-4 shrink-0" />
          <span>Settings</span>
        </RouterLink>

        <RouterLink
          to="/"
          class="flex items-center gap-3 px-3 py-2 rounded-lg text-[13px] font-medium text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] transition-colors"
          @click="mobileOpen = false"
        >
          <ExternalLink class="w-4 h-4 shrink-0" />
          <span>Public Status Page</span>
        </RouterLink>

        <button
          type="button"
          class="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-[13px] font-medium text-[#df484a] hover:bg-[#df484a]/10 transition-colors cursor-pointer"
          @click="handleLogout"
        >
          <LogOut class="w-4 h-4 shrink-0" />
          <span>Sign Out</span>
        </button>
      </div>
    </aside>

    <!-- Main Content -->
    <div class="flex-1 min-w-0 flex flex-col">
      <!-- Desktop Top-Right Utility Bar (Dark Mode Switch) -->
      <div class="hidden lg:flex items-center justify-end px-8 pt-5 pb-1">
        <button
          type="button"
          :title="themeStore.isDark ? 'Switch to Light Mode' : 'Switch to Dark Mode'"
          class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] text-[12px] font-medium text-[#687790] dark:text-[#e2e8f0] hover:text-[#131a26] dark:hover:text-white transition-colors cursor-pointer"
          @click="themeStore.toggleDark()"
        >
          <Sun v-if="themeStore.isDark" class="w-4 h-4 text-[#f59e0b]" />
          <Moon v-else class="w-4 h-4" />
          <span>{{ themeStore.isDark ? 'Light' : 'Dark' }}</span>
        </button>
      </div>

      <main class="flex-1 min-w-0 p-4 sm:p-6 lg:px-8 lg:pb-8 lg:pt-3 max-w-6xl w-full mx-auto">
        <RouterView />
      </main>
    </div>
  </div>
</template>
