<script setup lang="ts">
defineOptions({ name: 'AppAdminLayout' })
import {
  ArrowUpCircle,
  BarChart3,
  Bell,
  CheckCircle2,
  Database,
  ExternalLink,
  FileText,
  KeyRound,
  LayoutDashboard,
  Loader2,
  LogOut,
  Menu,
  Moon,
  Server,
  Settings,
  Sun,
  X,
} from 'lucide-vue-next'
import { onMounted, onUnmounted, ref } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import logoSvg from '@/assets/logo.svg'
import { triggerSystemUpdate } from '@/services/admin.service'
import {
  fetchAppVersion,
  fetchVersionStatus,
  pingHealthVersion,
  type VersionStatus,
} from '@/services/status.service'
import { useAuthStore } from '@/stores/authStore'
import { useThemeStore } from '@/stores/themeStore'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const themeStore = useThemeStore()

const mobileOpen = ref(false)
const appVersion = ref('')
const versionStatus = ref<VersionStatus | null>(null)

// Self-update modal state
const updateModalOpen = ref(false)
const updatePhase = ref<'confirm' | 'updating' | 'success' | 'error'>('confirm')
const updateTargetVersion = ref('')
const updateErrorMsg = ref('')

let versionPollTimer: number | null = null
let healthPollTimer: number | null = null

async function refreshVersionStatus() {
  try {
    const status = await fetchVersionStatus()
    versionStatus.value = status
    if (status.current_version) {
      appVersion.value = status.current_version
    }
  } catch {
    // Ignore transient polling failures
  }
}

function stopHealthPolling() {
  if (healthPollTimer !== null) {
    window.clearInterval(healthPollTimer)
    healthPollTimer = null
  }
}

function openUpdateModal() {
  if (!versionStatus.value?.has_update) return
  updateTargetVersion.value = versionStatus.value.latest_version
  updateErrorMsg.value = ''
  updatePhase.value = 'confirm'
  updateModalOpen.value = true
}

function closeUpdateModal() {
  if (updatePhase.value === 'updating') return
  stopHealthPolling()
  updateModalOpen.value = false
}

async function confirmSelfUpdate() {
  updatePhase.value = 'updating'
  updateErrorMsg.value = ''
  try {
    const res = await triggerSystemUpdate()
    updateTargetVersion.value = res.target_version
  } catch {
    updatePhase.value = 'error'
    updateErrorMsg.value = 'Gagal memulai proses update pada backend.'
    return
  }

  let attempts = 0
  const maxAttempts = 60 // ~90 seconds
  stopHealthPolling()
  healthPollTimer = window.setInterval(async () => {
    attempts += 1
    const liveVersion = await pingHealthVersion()
    if (liveVersion && liveVersion === updateTargetVersion.value) {
      stopHealthPolling()
      appVersion.value = liveVersion
      if (versionStatus.value) {
        versionStatus.value = {
          ...versionStatus.value,
          current_version: liveVersion,
          has_update: false,
          updating: false,
        }
      }
      updatePhase.value = 'success'
      return
    }
    if (attempts >= maxAttempts) {
      stopHealthPolling()
      updatePhase.value = 'error'
      updateErrorMsg.value =
        'Timeout menunggu server aktif dengan versi terbaru. Silakan cek status service.'
    }
  }, 1500)
}

function reloadPage() {
  window.location.reload()
}

onMounted(async () => {
  appVersion.value = await fetchAppVersion()
  await refreshVersionStatus()
  versionPollTimer = window.setInterval(() => {
    void refreshVersionStatus()
  }, 10_000)
})

onUnmounted(() => {
  if (versionPollTimer !== null) {
    window.clearInterval(versionPollTimer)
    versionPollTimer = null
  }
  stopHealthPolling()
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
            <div class="flex items-center gap-1.5 flex-wrap">
              <span class="font-bold text-[16px] leading-tight dark:text-white">Lifetime</span>
              <span
                v-if="appVersion"
                class="inline-flex items-center px-1.5 py-0.5 rounded bg-[#10b981]/10 border border-[#10b981]/25 text-[10px] font-semibold text-[#059669] dark:text-[#34d399]"
              >
                {{ appVersion }}
              </span>
              <button
                v-if="versionStatus?.has_update"
                type="button"
                class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-amber-500/15 hover:bg-amber-500/25 border border-amber-500/35 text-[10px] font-semibold text-amber-600 dark:text-amber-400 cursor-pointer transition-colors"
                @click.stop.prevent="openUpdateModal"
              >
                <ArrowUpCircle class="w-3 h-3" />
                <span>Update</span>
              </button>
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

        <a
          href="/"
          target="_blank"
          rel="noopener noreferrer"
          class="flex items-center gap-3 px-3 py-2 rounded-lg text-[13px] font-medium text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] transition-colors"
          @click="mobileOpen = false"
        >
          <ExternalLink class="w-4 h-4 shrink-0" />
          <span>Public Status Page</span>
        </a>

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

    <!-- Self-Update Modal -->
    <div
      v-if="updateModalOpen"
      class="fixed inset-0 z-[70] flex items-center justify-center bg-black/50 p-4"
    >
      <div
        class="w-full max-w-md rounded-xl bg-white dark:bg-[#131a26] border border-[#e5e5e5] dark:border-[#243044] shadow-2xl overflow-hidden"
      >
        <div
          class="px-5 py-4 border-b border-[#e5e5e5] dark:border-[#243044] flex items-center justify-between"
        >
          <div class="flex items-center gap-2">
            <ArrowUpCircle class="w-4 h-4 text-[#10b981]" />
            <h3 class="text-[15px] font-bold text-[#131a26] dark:text-white">
              Update Aplikasi
            </h3>
          </div>
          <button
            v-if="updatePhase !== 'updating'"
            type="button"
            class="p-1 rounded-lg text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white cursor-pointer"
            @click="closeUpdateModal"
          >
            <X class="w-4 h-4" />
          </button>
        </div>

        <div class="p-6">
          <!-- Confirm -->
          <div v-if="updatePhase === 'confirm'" class="space-y-5">
            <p class="text-[13px] text-[#687790] dark:text-[#94a3b8] leading-relaxed">
              Apakah Anda yakin ingin mengupdate Lifetime dari
              <span class="font-semibold text-[#131a26] dark:text-white">{{
                appVersion || 'versi saat ini'
              }}</span>
              ke versi terbaru
              <span class="font-semibold text-[#10b981]">{{ updateTargetVersion }}</span
              >?
            </p>
            <div class="flex justify-end gap-2">
              <button
                type="button"
                class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] cursor-pointer"
                @click="closeUpdateModal"
              >
                Batal
              </button>
              <button
                type="button"
                class="px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] text-white text-[13px] font-medium cursor-pointer"
                @click="confirmSelfUpdate"
              >
                Ya, Update
              </button>
            </div>
          </div>

          <!-- Updating Loader + Health Polling -->
          <div v-else-if="updatePhase === 'updating'" class="py-4 text-center space-y-3">
            <Loader2 class="w-10 h-10 text-[#10b981] animate-spin mx-auto" />
            <div class="text-[14px] font-semibold text-[#131a26] dark:text-white">
              Mengupdate ke {{ updateTargetVersion }}...
            </div>
            <p class="text-[12px] text-[#687790] dark:text-[#94a3b8]">
              Mengunduh binary terbaru & melakukan ping ke server sampai versi
              {{ updateTargetVersion }} aktif.
            </p>
          </div>

          <!-- Success Green Checkmark -->
          <div v-else-if="updatePhase === 'success'" class="py-3 text-center space-y-4">
            <CheckCircle2 class="w-12 h-12 text-[#10b981] mx-auto" />
            <div class="space-y-1">
              <div class="text-[15px] font-bold text-[#131a26] dark:text-white">
                Aplikasi berhasil diupdate!
              </div>
              <p class="text-[12px] text-[#687790] dark:text-[#94a3b8]">
                Lifetime sekarang berjalan pada versi
                <span class="font-semibold text-[#10b981]">{{ updateTargetVersion }}</span
                >.
              </p>
            </div>
            <div class="flex justify-center gap-2 pt-1">
              <button
                type="button"
                class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] cursor-pointer"
                @click="closeUpdateModal"
              >
                Tutup
              </button>
              <button
                type="button"
                class="px-4 py-2 rounded-lg bg-[#10b981] hover:bg-[#059669] text-white text-[13px] font-medium cursor-pointer"
                @click="reloadPage"
              >
                Muat Ulang
              </button>
            </div>
          </div>

          <!-- Error -->
          <div v-else class="space-y-4">
            <div
              class="rounded-lg bg-[#df484a]/10 border border-[#df484a]/20 px-3.5 py-2.5 text-[12px] text-[#df484a]"
            >
              {{ updateErrorMsg }}
            </div>
            <div class="flex justify-end">
              <button
                type="button"
                class="px-3.5 py-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] text-[13px] text-[#687790] dark:text-[#94a3b8] cursor-pointer"
                @click="closeUpdateModal"
              >
                Tutup
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
