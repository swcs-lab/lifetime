<script setup lang="ts">
defineOptions({ name: 'AppAdminLayout' })
import {
  Activity,
  BarChart3,
  ExternalLink,
  FileText,
  LayoutDashboard,
  LogOut,
  Menu,
  Server,
  Settings,
  X,
} from 'lucide-vue-next'
import { ref } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/authStore'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const mobileOpen = ref(false)

const navItems = [
  { label: 'Dashboard', to: '/app/dashboard', icon: LayoutDashboard },
  { label: 'Analytics', to: '/app/analytics', icon: BarChart3 },
  { label: 'Servers', to: '/app/servers', icon: Server },
  { label: 'Reports', to: '/app/reports', icon: FileText },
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
  <div class="min-h-screen bg-[#f8f9fb] text-[#131a26] flex flex-col lg:flex-row">
    <!-- Mobile Top Bar -->
    <header
      class="lg:hidden sticky top-0 z-30 bg-white border-b border-[#e5e5e5] px-4 py-3 flex items-center justify-between"
    >
      <RouterLink to="/app/dashboard" class="flex items-center gap-2">
        <span
          class="w-8 h-8 rounded-lg bg-gradient-to-br from-[#10b981] to-[#059669] text-white flex items-center justify-center"
        >
          <Activity class="w-4 h-4" />
        </span>
        <span class="font-bold text-[16px]">Lifetime</span>
      </RouterLink>

      <button
        type="button"
        aria-label="Open menu"
        class="p-2 rounded-lg border border-[#e5e5e5] text-[#131a26] hover:bg-[#f1f4f8] cursor-pointer"
        @click="mobileOpen = true"
      >
        <Menu class="w-5 h-5" />
      </button>
    </header>

    <!-- Mobile Backdrop -->
    <div
      v-if="mobileOpen"
      class="fixed inset-0 z-40 bg-black/40 lg:hidden"
      @click="mobileOpen = false"
    />

    <!-- Sidebar -->
    <aside
      class="fixed lg:sticky top-0 left-0 z-50 h-screen w-64 bg-white border-r border-[#e5e5e5] flex flex-col transition-transform duration-200 lg:translate-x-0 shrink-0"
      :class="mobileOpen ? 'translate-x-0' : '-translate-x-full'"
    >
      <div class="px-5 py-4 border-b border-[#e5e5e5] flex items-center justify-between">
        <RouterLink to="/app/dashboard" class="flex items-center gap-2.5" @click="mobileOpen = false">
          <span
            class="w-8 h-8 rounded-lg bg-gradient-to-br from-[#10b981] to-[#059669] text-white flex items-center justify-center shadow-sm"
          >
            <Activity class="w-4 h-4" />
          </span>
          <div>
            <div class="font-bold text-[16px] leading-tight">Lifetime</div>
            <div class="text-[11px] text-[#687790]">SWCS Foundation</div>
          </div>
        </RouterLink>

        <button
          type="button"
          aria-label="Close menu"
          class="lg:hidden p-1.5 rounded-lg text-[#687790] hover:text-[#131a26] cursor-pointer"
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
              ? 'bg-[#131a26] text-white'
              : 'text-[#687790] hover:text-[#131a26] hover:bg-[#f1f4f8]'
          "
          @click="mobileOpen = false"
        >
          <component :is="item.icon" class="w-4 h-4 shrink-0" />
          <span>{{ item.label }}</span>
        </RouterLink>
      </nav>

      <div class="p-3 border-t border-[#e5e5e5] space-y-1">
        <RouterLink
          to="/app/settings"
          class="flex items-center gap-3 px-3 py-2 rounded-lg text-[13px] font-medium transition-colors"
          :class="
            isActive('/app/settings')
              ? 'bg-[#131a26] text-white'
              : 'text-[#687790] hover:text-[#131a26] hover:bg-[#f1f4f8]'
          "
          @click="mobileOpen = false"
        >
          <Settings class="w-4 h-4 shrink-0" />
          <span>Settings</span>
        </RouterLink>

        <RouterLink
          to="/"
          class="flex items-center gap-3 px-3 py-2 rounded-lg text-[13px] font-medium text-[#687790] hover:text-[#131a26] hover:bg-[#f1f4f8] transition-colors"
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
    <main class="flex-1 min-w-0 p-4 sm:p-6 lg:p-8 max-w-6xl w-full mx-auto">
      <RouterView />
    </main>
  </div>
</template>
