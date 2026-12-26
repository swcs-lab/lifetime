import type { RouteRecordRaw } from 'vue-router'

export const historyRoutes: RouteRecordRaw[] = [
  {
    path: '/history',
    name: 'status-history',
    component: () => import('@/views/public/history/History.vue'),
  },
]
