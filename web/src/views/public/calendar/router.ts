import type { RouteRecordRaw } from 'vue-router'

export const calendarRoutes: RouteRecordRaw[] = [
  {
    path: '/server/:id/calendar',
    name: 'status-calendar',
    component: () => import('@/views/public/calendar/Calendar.vue'),
  },
]
