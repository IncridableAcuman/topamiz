import { z } from 'zod'

/** Mirrors backend validation (internal/platform/validate). */
export const emailSchema = z.string().trim().min(1, 'Emailni kiriting').email("Email manzili noto'g'ri").max(254)

export const passwordSchema = z
  .string()
  .min(8, "Parol kamida 8 ta belgidan iborat bo'lishi kerak")
  .max(128, 'Parol juda uzun')
  .refine((v) => /\p{L}/u.test(v) && /\p{N}/u.test(v), "Parolda kamida bitta harf va bitta raqam bo'lishi kerak")

export const fullNameSchema = z.string().trim().min(2, 'Ism juda qisqa').max(100, 'Ism juda uzun')

export const loginSchema = z.object({
  email: emailSchema,
  password: z.string().min(1, 'Parolni kiriting'),
})

export const registerSchema = z
  .object({
    full_name: fullNameSchema,
    email: emailSchema,
    password: passwordSchema,
    confirm: z.string(),
    terms: z.boolean().refine((v) => v, 'Shartlarga rozilik bildiring'),
  })
  .refine((d) => d.password === d.confirm, { path: ['confirm'], message: 'Parollar mos kelmadi' })

export const forgotSchema = z.object({ email: emailSchema })

export const resetSchema = z
  .object({ password: passwordSchema, confirm: z.string() })
  .refine((d) => d.password === d.confirm, { path: ['confirm'], message: 'Parollar mos kelmadi' })

export const changePasswordSchema = z
  .object({ current_password: z.string().min(1, 'Joriy parolni kiriting'), new_password: passwordSchema, confirm: z.string() })
  .refine((d) => d.new_password === d.confirm, { path: ['confirm'], message: 'Parollar mos kelmadi' })
  .refine((d) => d.new_password !== d.current_password, { path: ['new_password'], message: 'Yangi parol eskisidan farq qilishi kerak' })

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
    .refine((v) => v === '' || /^\+998\d{9}$/.test(v.replace(/[\s\-()]/g, '')), "Telefon raqami +998XXXXXXXXX ko'rinishida bo'lishi kerak"),
})

export type LoginValues = z.infer<typeof loginSchema>
export type RegisterValues = z.infer<typeof registerSchema>
export type ForgotValues = z.infer<typeof forgotSchema>
export type ResetValues = z.infer<typeof resetSchema>
export type ChangePasswordValues = z.infer<typeof changePasswordSchema>
export type ProfileValues = z.infer<typeof profileSchema>
