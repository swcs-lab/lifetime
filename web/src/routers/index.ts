import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/authStore'
import { appRoutes } from '@/views/app/router'
import { authRoutes } from '@/views/auth/router'
import { calendarRoutes } from '@/views/public/calendar/router'
import { detailRoutes } from '@/views/public/detail/router'
import { historyRoutes } from '@/views/public/history/router'
import { homeRoutes } from '@/views/public/home/router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    ...homeRoutes,
    ...historyRoutes,
    ...authRoutes,
    ...appRoutes,
    ...calendarRoutes,
    ...detailRoutes,
  ],
})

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

export default router
