import type { RouteRecordRaw } from 'vue-router'

export const detailRoutes: RouteRecordRaw[] = [
  {
    path: '/server/:id',
    name: 'status-detail',
    component: () => import('@/views/public/detail/Detail.vue'),
  },
]
