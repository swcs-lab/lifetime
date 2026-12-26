import type { RouteRecordRaw } from 'vue-router'

export const integrationRoutes: RouteRecordRaw[] = [
  {
    path: '/integration',
    name: 'status-integration',
    component: () => import('@/views/public/integration/Integration.vue'),
  },
]
