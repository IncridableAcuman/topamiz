import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { cn } from '@/lib/utils'
import { avatarSrc, initials } from './avatar'
import type { Me } from './types'

export function UserAvatar({ user, className }: { user: Pick<Me, 'full_name' | 'avatar_url'>; className?: string }) {
  return (
    <Avatar className={cn('bg-secondary', className)}>
      {user.avatar_url && <AvatarImage src={avatarSrc(user.avatar_url)} alt="" />}
      <AvatarFallback className="bg-secondary font-semibold text-secondary-foreground">{initials(user.full_name)}</AvatarFallback>
    </Avatar>
  )
}
