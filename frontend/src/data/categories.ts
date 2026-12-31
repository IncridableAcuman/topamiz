import {
  Briefcase,
  Dog,
  FileText,
  Gem,
  KeyRound,
  Laptop,
  type LucideIcon,
  Package,
  Shirt,
  Smartphone,
  Wallet,
} from 'lucide-react'

/** Static until the Categories module ships in Phase 2. */
/** Names live in i18n (`categories.<slug>`). */
export type CategorySlug = 'phones' | 'documents' | 'wallets' | 'keys' | 'electronics' | 'bags' | 'jewelry' | 'pets' | 'clothing' | 'other'
export type Category = { slug: CategorySlug; icon: LucideIcon }

export const CATEGORIES: Category[] = [
  { slug: 'phones', icon: Smartphone },
  { slug: 'documents', icon: FileText },
  { slug: 'wallets', icon: Wallet },
  { slug: 'keys', icon: KeyRound },
  { slug: 'electronics', icon: Laptop },
  { slug: 'bags', icon: Briefcase },
  { slug: 'jewelry', icon: Gem },
  { slug: 'pets', icon: Dog },
  { slug: 'clothing', icon: Shirt },
  { slug: 'other', icon: Package },
]
