export type Role = 'user' | 'moderator' | 'admin'
export type UserStatus = 'active' | 'suspended' | 'blocked'

/** Private profile of the signed-in user (GET /api/v1/me). */
export type Me = {
  id: string
  email: string
  full_name: string
  phone: string | null
  email_verified: boolean
  phone_verified: boolean
  role: Role
  status: UserStatus
  avatar_url: string | null
  locale?: 'uz' | 'ru' | 'en'
  created_at: string
}

/** What other users may see about someone: no contact data. */
export type PublicProfile = {
  id: string
  display_name: string
  avatar_url: string | null
  email_verified: boolean
  phone_verified: boolean
  member_since: string
}

export type AuthResponse = {
  access_token: string
  token_type: 'Bearer'
  expires_at: string
  user: Me
}

export type Session = {
  id: string
  user_agent: string
  ip: string
  created_at: string
  last_used_at: string
  current: boolean
}

export type MessageResponse = { message: string }
