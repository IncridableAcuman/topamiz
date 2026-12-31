import { z } from 'zod'

/**
 * Mirrors backend validation (internal/platform/validate). Messages are i18n
 * keys; <Field> translates them in the current language.
 */
export const emailSchema = z.string().trim().min(1, 'validation.emailRequired').email('validation.emailInvalid').max(254, 'validation.emailTooLong')

export const passwordSchema = z
  .string()
  .min(8, 'validation.passwordMin')
  .max(128, 'validation.passwordMax')
  .refine((v) => /\p{L}/u.test(v) && /\p{N}/u.test(v), 'validation.passwordLetterDigit')

export const fullNameSchema = z.string().trim().min(2, 'validation.nameShort').max(100, 'validation.nameLong')

export const loginSchema = z.object({
  email: emailSchema,
  password: z.string().min(1, 'validation.passwordRequired'),
})

export const registerSchema = z
  .object({
    full_name: fullNameSchema,
    email: emailSchema,
    password: passwordSchema,
    confirm: z.string(),
    terms: z.boolean().refine((v) => v, 'validation.termsRequired'),
  })
  .refine((d) => d.password === d.confirm, { path: ['confirm'], message: 'validation.passwordsMismatch' })

export const forgotSchema = z.object({ email: emailSchema })

export const resetSchema = z
  .object({ password: passwordSchema, confirm: z.string() })
  .refine((d) => d.password === d.confirm, { path: ['confirm'], message: 'validation.passwordsMismatch' })

export const changePasswordSchema = z
  .object({ current_password: z.string().min(1, 'validation.currentPasswordRequired'), new_password: passwordSchema, confirm: z.string() })
  .refine((d) => d.new_password === d.confirm, { path: ['confirm'], message: 'validation.passwordsMismatch' })
  .refine((d) => d.new_password !== d.current_password, { path: ['new_password'], message: 'validation.newPasswordSame' })

/** +998 90 123 45 67 → +998901234567; empty → null. */
export function normalizePhone(v: string): string | null {
  const s = v.replace(/[\s\-()]/g, '')
  return s === '' ? null : s
}

export const profileSchema = z.object({
  full_name: fullNameSchema,
  phone: z
    .string()
    .trim()
    .refine((v) => v === '' || /^\+998\d{9}$/.test(v.replace(/[\s\-()]/g, '')), 'validation.phoneFormat'),
})

export type LoginValues = z.infer<typeof loginSchema>
export type RegisterValues = z.infer<typeof registerSchema>
export type ForgotValues = z.infer<typeof forgotSchema>
export type ResetValues = z.infer<typeof resetSchema>
export type ChangePasswordValues = z.infer<typeof changePasswordSchema>
export type ProfileValues = z.infer<typeof profileSchema>
