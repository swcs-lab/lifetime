import ky from 'ky'
import type { z } from 'zod'

export const http = ky.create({
  prefix: '/api/v1',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
  hooks: {
    beforeRequest: [
      ({ request }) => {
        if (typeof localStorage !== 'undefined' && !request.headers.has('Authorization')) {
          const token = localStorage.getItem('lifetime_token')
          if (token) {
            request.headers.set('Authorization', `Bearer ${token}`)
          }
        }
      },
    ],
  },
})

export async function parseResponse<T extends z.ZodTypeAny>(
  promise: Promise<unknown>,
  schema: T,
): Promise<z.infer<T>> {
  const data = await promise
  return schema.parse(data)
}
