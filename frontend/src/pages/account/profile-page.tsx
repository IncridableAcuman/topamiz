import { zodResolver } from '@hookform/resolvers/zod'
import { BadgeCheck, Camera, Lock, Trash2 } from 'lucide-react'
import { type ChangeEvent, useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { describedBy } from '@/components/forms/described-by'
import { Field } from '@/components/forms/field'
import { SubmitButton } from '@/components/forms/submit-button'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useDeleteAvatar, useUpdateProfile, useUploadAvatar } from '@/features/auth/hooks'
import { normalizePhone, type ProfileValues, profileSchema } from '@/features/auth/schemas'
import { useAuthStore } from '@/features/auth/store'
import { UserAvatar } from '@/features/auth/user-avatar'
import { ApiError } from '@/lib/api'
import { applyServerErrors } from '@/lib/form-errors'
import { SectionCard } from './account-layout'

const MAX_AVATAR = 5 * 1024 * 1024
const AVATAR_TYPES = ['image/jpeg', 'image/png', 'image/webp']

export function ProfilePage() {
  const user = useAuthStore((s) => s.user)!
  return (
    <div className="space-y-6">
      <AvatarSection />
      <SectionCard title="Shaxsiy ma’lumotlar" description="Boshqa foydalanuvchilarga faqat ismingiz va familiyangizning bosh harfi ko‘rinadi.">
        <ProfileForm key={user.id} />
      </SectionCard>
    </div>
  )
}

function AvatarSection() {
  const user = useAuthStore((s) => s.user)!
  const upload = useUploadAvatar()
  const remove = useDeleteAvatar()
  const input = useRef<HTMLInputElement>(null)
  const [error, setError] = useState<string | null>(null)

  function onFile(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    e.target.value = ''
    if (!file) return
    setError(null)
    if (!AVATAR_TYPES.includes(file.type)) return setError('Faqat JPEG, PNG yoki WebP rasm yuklash mumkin.')
    if (file.size > MAX_AVATAR) return setError('Rasm hajmi 5 MB dan oshmasligi kerak.')
    upload.mutate(file, {
      onSuccess: () => toast.success('Rasm yangilandi'),
      onError: (err) => setError(err instanceof ApiError ? err.message : 'Rasmni yuklab bo‘lmadi'),
    })
  }

  return (
    <SectionCard title="Profil rasmi" description="Rasmdagi joylashuv va boshqa metama’lumotlar avtomatik o‘chiriladi.">
      <div className="flex flex-wrap items-center gap-5">
        <UserAvatar user={user} className="size-20 text-2xl" />
        <div className="flex flex-wrap gap-2">
          <input ref={input} type="file" accept={AVATAR_TYPES.join(',')} className="sr-only" onChange={onFile} aria-label="Profil rasmini tanlash" data-testid="avatar-input" />
          <Button variant="outline" size="lg" className="h-10" onClick={() => input.current?.click()} disabled={upload.isPending}>
            <Camera aria-hidden /> {upload.isPending ? 'Yuklanmoqda…' : 'Rasm yuklash'}
          </Button>
          {user.avatar_url && (
            <Button variant="ghost" size="lg" className="h-10 text-destructive hover:text-destructive" onClick={() => remove.mutate(undefined, { onSuccess: () => toast.success('Rasm o‘chirildi') })} disabled={remove.isPending}>
              <Trash2 aria-hidden /> O‘chirish
            </Button>
          )}
        </div>
      </div>
      {error && <p className="mt-3 text-sm text-destructive" role="alert">{error}</p>}
    </SectionCard>
  )
}

function ProfileForm() {
  const user = useAuthStore((s) => s.user)!
  const update = useUpdateProfile()
  const { register, handleSubmit, setError, reset, formState: { errors, isDirty } } = useForm<ProfileValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: { full_name: user.full_name, phone: user.phone ?? '' },
  })

  const onSubmit = handleSubmit(async (v) => {
    try {
      const me = await update.mutateAsync({ full_name: v.full_name.trim(), phone: normalizePhone(v.phone) })
      reset({ full_name: me.full_name, phone: me.phone ?? '' })
      toast.success('Ma’lumotlar saqlandi')
    } catch (err) {
      const msg = applyServerErrors(err, setError, ['full_name', 'phone'])
      if (msg) toast.error(msg)
    }
  })

  return (
    <form onSubmit={onSubmit} noValidate className="space-y-4">
      <Field id="email" label="Email" hint={user.email_verified ? undefined : 'Tasdiqlanmagan'}>
        <div className="relative">
          <Input id="email" value={user.email} readOnly disabled className="h-11 pr-28" />
          {user.email_verified && (
            <span className="absolute inset-y-0 right-3 flex items-center gap-1 text-xs font-medium text-found">
              <BadgeCheck className="size-4" aria-hidden /> Tasdiqlangan
            </span>
          )}
        </div>
      </Field>
      <Field id="full_name" label="Ism va familiya" error={errors.full_name?.message}>
        <Input id="full_name" autoComplete="name" className="h-11" aria-invalid={!!errors.full_name} aria-describedby={describedBy('full_name', errors.full_name?.message)} {...register('full_name')} />
      </Field>
      <Field
        id="phone"
        label="Telefon raqami (ixtiyoriy)"
        error={errors.phone?.message}
        hint={
          <span className="inline-flex items-center gap-1">
            <Lock className="size-3" aria-hidden /> Hech kimga ko‘rsatilmaydi. Faqat muhim xabarnomalar uchun.
          </span>
        }
      >
        <Input id="phone" type="tel" inputMode="tel" autoComplete="tel" placeholder="+998 90 123 45 67" className="h-11" aria-invalid={!!errors.phone} aria-describedby={describedBy('phone', errors.phone?.message, true)} {...register('phone')} />
      </Field>
      <div className="flex justify-end">
        <SubmitButton pending={update.isPending} className="w-auto px-6">
          Saqlash
        </SubmitButton>
      </div>
      <p className="sr-only" aria-live="polite">{isDirty ? 'Saqlanmagan o‘zgarishlar bor' : ''}</p>
    </form>
  )
}
