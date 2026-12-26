import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

const DailyRatioSchema = z.object({
  date: z.string(),
  ratio: z.string(),
  avg_latency_ms: z.number().optional().default(0),
  label: z.string(),
  color: z.string(),
})

const OverallUptimeSchema = z.object({
  last_24_hours: z.string(),
  last_7_days: z.string(),
  last_30_days: z.string(),
  last_90_days: z.string(),
})

const OverallLatencySchema = z.object({
  last_24_hours_ms: z.number(),
  last_7_days_ms: z.number(),
  last_30_days_ms: z.number(),
  last_90_days_ms: z.number(),
})

const PublicMonitorSummarySchema = z.object({
  id: z.string(),
  group_id: z.string().optional().default(''),
  name: z.string(),
  source: z.string().optional().default('ping'),
  status: z.string(),
  status_class: z.string(),
  uptime_90_days: z.string(),
  check_interval_label: z.string(),
  group_name: z.string(),
  last_response_time_ms: z.number(),
  daily_ratios: z.array(DailyRatioSchema),
})

const LatestDowntimeSchema = z
  .object({
    monitor_name: z.string(),
    recorded_at: z.string(),
    duration: z.string(),
  })
  .optional()

const PublicStatusOverviewSchema = z.object({
  title: z.string(),
  overall_status: z.string(),
  down_count: z.number(),
  up_count: z.number(),
  paused_count: z.number(),
  total_count: z.number(),
  latest_downtime: LatestDowntimeSchema,
  overall_uptime: OverallUptimeSchema,
  overall_latency: OverallLatencySchema.optional(),
  monitors: z.array(PublicMonitorSummarySchema),
  page: z.number(),
  limit: z.number(),
  total_pages: z.number(),
  updated_at: z.string(),
})

const PublicEventItemSchema = z.object({
  id: z.number(),
  monitor_id: z.string(),
  monitor_name: z.string(),
  class: z.string(),
  label: z.string(),
  date: z.string(),
  date_iso: z.string(),
  duration: z.string(),
  reason_code: z.string(),
  reason_short: z.string(),
  reason_full: z.string(),
})

const PublicMonitorDetailSchema = z.object({
  title: z.string(),
  monitor: PublicMonitorSummarySchema,
  overall_uptime: OverallUptimeSchema,
  response_time: z.object({
    avg_ms: z.number(),
    max_ms: z.number(),
    min_ms: z.number(),
    points: z.array(
      z.object({
        timestamp: z.string(),
        value_ms: z.number(),
        status: z.string().optional().default('up'),
      }),
    ),
  }),
  events: z.array(PublicEventItemSchema),
  has_more_events: z.boolean(),
  latest_downtime: LatestDowntimeSchema,
  updated_at: z.string(),
})

const PublicMonitorCalendarSchema = z.object({
  monitor: z.object({
    id: z.string(),
    name: z.string(),
    status: z.string(),
  }),
  monitors: z.array(
    z.object({
      id: z.string(),
      name: z.string(),
      status: z.string(),
    }),
  ),
  daily_ratios: z.array(DailyRatioSchema),
})

const PublicEventFeedSchema = z.object({
  announcements: z.array(
    z.object({
      id: z.number(),
      title: z.string(),
      message: z.string(),
      status: z.string(),
      created_at: z.string(),
    }),
  ),
  events: z.array(PublicEventItemSchema),
  meta: z.object({
    count: z.number(),
    date_range: z.object({
      from: z.string(),
      to: z.string(),
    }),
  }),
})

function envelope<T extends z.ZodTypeAny>(dataSchema: T) {
  return z.object({
    success: z.boolean(),
    message: z.string(),
    data: dataSchema,
  })
}

const AvailableYearsSchema = z.object({
  current_year: z.number(),
  years: z.array(z.number()),
})

const PublicSettingsSchema = z.object({
  site_title: z.string(),
  version: z.string().optional().default('v0'),
})

let cachedVersionPromise: Promise<string> | null = null

export function fetchAppVersion(): Promise<string> {
  if (!cachedVersionPromise) {
    cachedVersionPromise = parseResponse(
      http.get('public/settings').json(),
      envelope(PublicSettingsSchema),
    )
      .then((res) => res.data.version || 'v0')
      .catch(() => 'v0')
  }
  return cachedVersionPromise
}

const VersionStatusSchema = z.object({
  current_version: z.string(),
  latest_version: z.string(),
  has_update: z.boolean(),
  release_url: z.string().optional().default(''),
  updating: z.boolean().optional().default(false),
  last_checked_at: z.string().nullable().optional(),
  last_error: z.string().optional().default(''),
})

export type VersionStatus = z.infer<typeof VersionStatusSchema>

export async function fetchVersionStatus(): Promise<VersionStatus> {
  const res = await parseResponse(
    http.get('version', { cache: 'no-store' }).json(),
    envelope(VersionStatusSchema),
  )
  return res.data
}

export async function pingHealthVersion(): Promise<string> {
  try {
    const res = await fetch('/api/v1/health', { cache: 'no-store' })
    if (!res.ok) return ''
    const json = (await res.json()) as { data?: { version?: string } }
    return json?.data?.version ?? ''
  } catch {
    return ''
  }
}

export type DailyRatio = z.infer<typeof DailyRatioSchema>
export type PublicMonitorSummary = z.infer<typeof PublicMonitorSummarySchema>
export type PublicStatusOverview = z.infer<typeof PublicStatusOverviewSchema>
export type PublicMonitorDetail = z.infer<typeof PublicMonitorDetailSchema>
export type PublicMonitorCalendar = z.infer<typeof PublicMonitorCalendarSchema>
export type PublicEventItem = z.infer<typeof PublicEventItemSchema>
export type PublicEventFeed = z.infer<typeof PublicEventFeedSchema>
export type AvailableYears = z.infer<typeof AvailableYearsSchema>

export async function fetchAvailableYears(): Promise<AvailableYears> {
  const res = await parseResponse(http.get('public/years').json(), envelope(AvailableYearsSchema))
  return res.data
}

export async function fetchMonitorList(
  page = 1,
  limit = 20,
  year?: number,
): Promise<PublicStatusOverview> {
  const searchParams: Record<string, string | number> = { page, limit }
  if (year) searchParams.year = year
  const res = await parseResponse(
    http.get('public/monitors', { searchParams }).json(),
    envelope(PublicStatusOverviewSchema),
  )
  return res.data
}

export async function fetchMonitorDetail(
  id: number | string,
  page = 1,
  limit = 10,
  year?: number,
): Promise<PublicMonitorDetail> {
  const searchParams: Record<string, string | number> = { page, limit }
  if (year) searchParams.year = year
  const res = await parseResponse(
    http.get(`public/monitors/${id}`, { searchParams }).json(),
    envelope(PublicMonitorDetailSchema),
  )
  return res.data
}

export async function fetchMonitorCalendar(
  id: number | string,
  days = 365,
  year?: number,
): Promise<PublicMonitorCalendar> {
  const searchParams: Record<string, string | number> = { days }
  if (year) searchParams.year = year
  const res = await parseResponse(
    http.get(`public/monitors/${id}/calendar`, { searchParams }).json(),
    envelope(PublicMonitorCalendarSchema),
  )
  return res.data
}

export async function fetchEventFeed(
  from?: string,
  to?: string,
  year?: number,
): Promise<PublicEventFeed> {
  const searchParams: Record<string, string | number> = {}
  if (from) searchParams.from = from
  if (to) searchParams.to = to
  if (year) searchParams.year = year
  const res = await parseResponse(
    http.get('public/events', { searchParams }).json(),
    envelope(PublicEventFeedSchema),
  )
  return res.data
}
