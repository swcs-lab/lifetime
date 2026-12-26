import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

const LoginDataSchema = z.object({
  token: z.string().optional(),
  must_change_password: z.boolean(),
  requires_totp: z.boolean().optional(),
  totp_token: z.string().optional(),
})

const MeDataSchema = z.object({
  authenticated: z.boolean(),
  must_change_password: z.boolean(),
  totp_enabled: z.boolean().optional(),
})

const ChangePasswordDataSchema = z.object({
  must_change_password: z.boolean(),
})

const TOTPStatusSchema = z.object({
  enabled: z.boolean(),
})

const TOTPSetupSchema = z.object({
  secret: z.string(),
  otpauth_url: z.string(),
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

export async function verifyLoginTOTP(totpToken: string, code: string) {
  const res = await parseResponse(
    http.post('auth/verify-totp', { json: { totp_token: totpToken, code } }).json(),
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

export async function fetchTOTPStatus() {
  const res = await parseResponse(http.get('auth/totp').json(), envelope(TOTPStatusSchema))
  return res.data
}

export async function setupTOTP() {
  const res = await parseResponse(http.post('auth/totp/setup').json(), envelope(TOTPSetupSchema))
  return res.data
}

export async function enableTOTP(secret: string, code: string) {
  const res = await parseResponse(
    http.post('auth/totp/enable', { json: { secret, code } }).json(),
    envelope(TOTPStatusSchema),
  )
  return res.data
}

export async function disableTOTP() {
  const res = await parseResponse(http.post('auth/totp/disable').json(), envelope(TOTPStatusSchema))
  return res.data
}
