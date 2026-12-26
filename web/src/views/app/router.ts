import type { RouteRecordRaw } from 'vue-router'

export const appRoutes: RouteRecordRaw[] = [
  {
    path: '/app',
    component: () => import('@/views/app/AppLayout.vue'),
    meta: { requiresAuth: true },
    redirect: '/app/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'app-dashboard',
        component: () => import('@/views/app/dashboard/Dashboard.vue'),
      },
      {
        path: 'analytics',
        name: 'app-analytics',
        component: () => import('@/views/app/analytics/Analytics.vue'),
      },
      {
        path: 'servers',
        name: 'app-servers',
        component: () => import('@/views/app/servers/Servers.vue'),
      },
      {
        path: 'api-keys',
        name: 'app-api-keys',
        component: () => import('@/views/app/api-keys/ApiKeys.vue'),
      },
      {
        path: 'reports',
        name: 'app-reports',
        component: () => import('@/views/app/reports/Reports.vue'),
      },
      {
        path: 'notifications',
        name: 'app-notifications',
        component: () => import('@/views/app/notifications/Notifications.vue'),
      },
      {
        path: 'backup',
        name: 'app-backup',
        component: () => import('@/views/app/backup/Backup.vue'),
      },
      {
        path: 'settings',
        name: 'app-settings',
        component: () => import('@/views/app/settings/Settings.vue'),
      },
    ],
  },
]
