import { createRouter, createWebHistory } from 'vue-router'
import { z } from 'zod'
import { http, parseResponse } from '@/services/http'
import { useAuthStore } from '@/stores/authStore'
import { appRoutes } from '@/views/app/router'
import { authRoutes } from '@/views/auth/router'
import { calendarRoutes } from '@/views/public/calendar/router'
import { detailRoutes } from '@/views/public/detail/router'
import { historyRoutes } from '@/views/public/history/router'
import { homeRoutes } from '@/views/public/home/router'
import { integrationRoutes } from '@/views/public/integration/router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    ...homeRoutes,
    ...historyRoutes,
    ...integrationRoutes,
    ...authRoutes,
    ...appRoutes,
    ...calendarRoutes,
    ...detailRoutes,
  ],
})

let cachedSiteTitle = ''

async function resolveSiteTitle(): Promise<string> {
  if (cachedSiteTitle) return cachedSiteTitle
  try {
    const res = await parseResponse(
      http.get('public/settings').json(),
      z.object({
        success: z.boolean(),
        data: z.object({ site_title: z.string() }),
      }),
    )
    cachedSiteTitle = res.data.site_title || 'Lifetime'
    return cachedSiteTitle
  } catch {
    return 'Lifetime'
  }
}

router.beforeEach(async (to) => {
  if (!to.meta.requiresAuth) return true

  const authStore = useAuthStore()
  if (!authStore.isAuthenticated) {
    return '/login'
  }
  if (!authStore.verified) {
    const ok = await authStore.checkSession()
    if (!ok) return '/login'
  }
  if (authStore.mustChangePassword) {
    return '/login'
  }
  return true
})

router.afterEach(async (to) => {
  if (typeof document === 'undefined') return
  const siteTitle = await resolveSiteTitle()
  const sectionMap: Record<string, string> = {
    'status-history': 'History',
    'status-calendar': 'Calendar',
    'status-integration': 'Integration',
    'auth-login': 'Sign In',
    'app-dashboard': 'Dashboard',
    'app-analytics': 'Analytics',
    'app-servers': 'Servers',
    'app-api-keys': 'API Keys',
    'app-reports': 'Reports',
    'app-notifications': 'Notifications',
    'app-backup': 'Backup',
    'app-settings': 'Settings',
  }
  const section = typeof to.name === 'string' ? sectionMap[to.name] : undefined
  document.title = section ? `${section} · ${siteTitle}` : siteTitle
})

export default router
