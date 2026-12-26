import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

const LoginDataSchema = z.object({
  token: z.string(),
  must_change_password: z.boolean(),
})

const MeDataSchema = z.object({
  authenticated: z.boolean(),
  must_change_password: z.boolean(),
})

const ChangePasswordDataSchema = z.object({
  must_change_password: z.boolean(),
})

function envelope<T extends z.ZodTypeAny>(dataSchema: T) {
  return z.object({
    success: z.boolean(),
    message: z.string(),
    data: dataSchema,
  })
}

export async function loginWithPassword(password: string) {
  const res = await parseResponse(
    http.post('auth/login', { json: { password } }).json(),
    envelope(LoginDataSchema),
  )
  return res.data
}

export async function changeAdminPassword(newPassword: string, confirmPassword: string) {
  const res = await parseResponse(
    http
      .post('auth/change-password', {
        json: { new_password: newPassword, confirm_password: confirmPassword },
      })
      .json(),
    envelope(ChangePasswordDataSchema),
  )
  return res.data
}

export async function fetchAuthMe() {
  const res = await parseResponse(http.get('auth/me').json(), envelope(MeDataSchema))
  return res.data
}
