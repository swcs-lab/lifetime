import type { RouteRecordRaw } from 'vue-router'

export const detailRoutes: RouteRecordRaw[] = [
  {
    path: '/:id',
    name: 'status-detail',
    component: () => import('@/views/public/detail/Detail.vue'),
  },
]
