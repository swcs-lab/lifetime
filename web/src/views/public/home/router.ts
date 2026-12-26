import type { RouteRecordRaw } from 'vue-router'

export const homeRoutes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'status-home',
    component: () => import('@/views/public/home/Home.vue'),
  },
]
