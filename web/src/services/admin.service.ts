import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

const MonitorSchema = z.object({
  id: z.string(),
  group_id: z.string().optional().default(''),
  name: z.string(),
  target: z.string(),
  source: z.string().optional().default('ping'),
  group_name: z.string().optional().default(''),
  status: z.string(),
  is_active: z.boolean(),
  last_response_time_ms: z.number(),
  created_at: z.string(),
})

const ServerGroupSchema = z.object({
  id: z.string(),
  name: z.string(),
  created_at: z.string(),
  monitors: z.array(MonitorSchema).optional().default([]),
})

const ApiKeySchema = z.object({
  id: z.string(),
  name: z.string(),
  key_prefix: z.string(),
  key_value: z.string().optional(),
  last_used_at: z.string().nullable().optional(),
  created_at: z.string(),
})

const CreateApiKeyDataSchema = z.object({
  api_key: ApiKeySchema,
  plain_key: z.string(),
})

const NotificationChannelSchema = z.object({
  id: z.number(),
  name: z.string(),
  type: z.enum(['discord', 'telegram', 'webhook']),
  config_json: z.string(),
  is_active: z.boolean(),
  created_at: z.string(),
})

const BackupFileSchema = z.object({
  name: z.string(),
  kind: z.string(),
  size_bytes: z.number(),
  size_human: z.string(),
  modified_at: z.string(),
})

export type AdminMonitor = z.infer<typeof MonitorSchema>
export type ServerGroup = z.infer<typeof ServerGroupSchema>
export type ApiKeyItem = z.infer<typeof ApiKeySchema>
export type NotificationChannel = z.infer<typeof NotificationChannelSchema>
export type BackupFile = z.infer<typeof BackupFileSchema>

export interface MonitorPayload {
  group_id: string
  name: string
  target: string
}

export interface NotificationPayload {
  name: string
  type: 'discord' | 'telegram' | 'webhook'
  config: Record<string, string>
}

function envelope<T extends z.ZodTypeAny>(dataSchema: T) {
  return z.object({
    success: z.boolean(),
    message: z.string(),
    data: dataSchema,
  })
}

export async function listServerGroups(): Promise<ServerGroup[]> {
  const res = await parseResponse(http.get('groups').json(), envelope(z.array(ServerGroupSchema)))
  return res.data
}

export async function createServerGroup(name: string): Promise<ServerGroup> {
  const res = await parseResponse(
    http.post('groups', { json: { name } }).json(),
    envelope(ServerGroupSchema),
  )
  return res.data
}

export async function updateServerGroup(id: string, name: string): Promise<ServerGroup> {
  const res = await parseResponse(
    http.put(`groups/${id}`, { json: { name } }).json(),
    envelope(ServerGroupSchema),
  )
  return res.data
}

export async function deleteServerGroup(id: string): Promise<void> {
  await http.delete(`groups/${id}`).json()
}

export async function listApiKeys(): Promise<ApiKeyItem[]> {
  const res = await parseResponse(http.get('api-keys').json(), envelope(z.array(ApiKeySchema)))
  return res.data
}

export async function createApiKey(name: string): Promise<{ api_key: ApiKeyItem; plain_key: string }> {
  const res = await parseResponse(
    http.post('api-keys', { json: { name } }).json(),
    envelope(CreateApiKeyDataSchema),
  )
  return res.data
}

export async function regenerateApiKey(
  id: string,
): Promise<{ api_key: ApiKeyItem; plain_key: string }> {
  const res = await parseResponse(
    http.post(`api-keys/${id}/regenerate`).json(),
    envelope(CreateApiKeyDataSchema),
  )
  return res.data
}

export async function deleteApiKey(id: string): Promise<void> {
  await http.delete(`api-keys/${id}`).json()
}

const SystemUpdateDataSchema = z.object({
  target_version: z.string(),
  status: z.string(),
})

export async function triggerSystemUpdate(): Promise<{ target_version: string; status: string }> {
  const res = await parseResponse(
    http.post('system/update').json(),
    envelope(SystemUpdateDataSchema),
  )
  return res.data
}

export async function listAdminMonitors(): Promise<AdminMonitor[]> {
  const res = await parseResponse(http.get('monitors').json(), envelope(z.array(MonitorSchema)))
  return res.data
}

export async function createAdminMonitor(payload: MonitorPayload): Promise<AdminMonitor> {
  const res = await parseResponse(
    http.post('monitors', { json: payload }).json(),
    envelope(MonitorSchema),
  )
  return res.data
}

export async function updateAdminMonitor(
  id: string,
  payload: MonitorPayload,
): Promise<AdminMonitor> {
  const res = await parseResponse(
    http.put(`monitors/${id}`, { json: payload }).json(),
    envelope(MonitorSchema),
  )
  return res.data
}

export async function toggleAdminMonitor(id: string): Promise<AdminMonitor> {
  const res = await parseResponse(
    http.patch(`monitors/${id}/toggle`).json(),
    envelope(MonitorSchema),
  )
  return res.data
}

export async function deleteAdminMonitor(id: string): Promise<void> {
  await http.delete(`monitors/${id}`).json()
}

export async function listNotifications(): Promise<NotificationChannel[]> {
  const res = await parseResponse(
    http.get('notifications').json(),
    envelope(z.array(NotificationChannelSchema)),
  )
  return res.data
}

export async function createNotification(
  payload: NotificationPayload,
): Promise<NotificationChannel> {
  const res = await parseResponse(
    http.post('notifications', { json: payload }).json(),
    envelope(NotificationChannelSchema),
  )
  return res.data
}

export async function updateNotification(
  id: number,
  payload: NotificationPayload,
): Promise<NotificationChannel> {
  const res = await parseResponse(
    http.put(`notifications/${id}`, { json: payload }).json(),
    envelope(NotificationChannelSchema),
  )
  return res.data
}

export async function toggleNotification(id: number): Promise<NotificationChannel> {
  const res = await parseResponse(
    http.patch(`notifications/${id}/toggle`).json(),
    envelope(NotificationChannelSchema),
  )
  return res.data
}

export async function deleteNotification(id: number): Promise<void> {
  await http.delete(`notifications/${id}`).json()
}

export async function testNotification(id: number): Promise<void> {
  await http.post(`notifications/${id}/test`).json()
}

export async function updateSiteSettings(siteTitle: string): Promise<void> {
  await http.put('settings', { json: { site_title: siteTitle } }).json()
}

export async function listBackups(): Promise<BackupFile[]> {
  const res = await parseResponse(http.get('backups').json(), envelope(z.array(BackupFileSchema)))
  return res.data
}

export async function downloadBackupFile(filename: string): Promise<void> {
  const blob = await http.get(`backups/${encodeURIComponent(filename)}/download`).blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}
