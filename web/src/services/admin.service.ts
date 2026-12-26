import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

const MonitorSchema = z.object({
  id: z.number(),
  name: z.string(),
  type: z.string(),
  target: z.string(),
  interval_seconds: z.number(),
  timeout_ms: z.number(),
  retries: z.number(),
  expected_status: z.number(),
  keyword: z.string().optional(),
  group_name: z.string(),
  status: z.string(),
  is_active: z.boolean(),
  last_response_time_ms: z.number(),
  created_at: z.string(),
})

export type AdminMonitor = z.infer<typeof MonitorSchema>

export interface MonitorPayload {
  name: string
  type: 'http' | 'tcp' | 'dns' | 'ping' | 'heartbeat'
  target: string
  interval_seconds: number
  timeout_ms: number
  retries: number
  expected_status: number
  keyword?: string
  group_name?: string
}

function envelope<T extends z.ZodTypeAny>(dataSchema: T) {
  return z.object({
    success: z.boolean(),
    message: z.string(),
    data: dataSchema,
  })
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
  id: number,
  payload: MonitorPayload,
): Promise<AdminMonitor> {
  const res = await parseResponse(
    http.put(`monitors/${id}`, { json: payload }).json(),
    envelope(MonitorSchema),
  )
  return res.data
}

export async function toggleAdminMonitor(id: number): Promise<AdminMonitor> {
  const res = await parseResponse(
    http.patch(`monitors/${id}/toggle`).json(),
    envelope(MonitorSchema),
  )
  return res.data
}

export async function deleteAdminMonitor(id: number): Promise<void> {
  await http.delete(`monitors/${id}`).json()
}

export async function updateSiteSettings(siteTitle: string): Promise<void> {
  await http.put('settings', { json: { site_title: siteTitle } }).json()
}
