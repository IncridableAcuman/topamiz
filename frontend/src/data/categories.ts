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
export type Category = { slug: string; name: string; icon: LucideIcon }

export const CATEGORIES: Category[] = [
  { slug: 'phones', name: 'Telefonlar', icon: Smartphone },
  { slug: 'documents', name: 'Hujjatlar', icon: FileText },
  { slug: 'wallets', name: 'Hamyonlar', icon: Wallet },
  { slug: 'keys', name: 'Kalitlar', icon: KeyRound },
  { slug: 'electronics', name: 'Elektronika', icon: Laptop },
  { slug: 'bags', name: 'Sumkalar', icon: Briefcase },
  { slug: 'jewelry', name: 'Zargarlik', icon: Gem },
  { slug: 'pets', name: 'Uy hayvonlari', icon: Dog },
  { slug: 'clothing', name: 'Kiyim-kechak', icon: Shirt },
  { slug: 'other', name: 'Boshqa', icon: Package },
]
