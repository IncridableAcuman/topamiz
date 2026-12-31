import {
  Baby,
  Bike,
  Briefcase,
  CreditCard,
  Gem,
  IdCard,
  KeyRound,
  Laptop,
  type LucideIcon,
  type LucideProps,
  Package,
  PawPrint,
  Shirt,
  Smartphone,
  Wallet,
} from 'lucide-react'
import { createElement } from 'react'

/** Backend icon names (lucide) → components. Unknown icons fall back to a box. */
const ICONS: Record<string, LucideIcon> = {
  smartphone: Smartphone,
  laptop: Laptop,
  'id-card': IdCard,
  'credit-card': CreditCard,
  wallet: Wallet,
  briefcase: Briefcase,
  'key-round': KeyRound,
  gem: Gem,
  shirt: Shirt,
  'paw-print': PawPrint,
  baby: Baby,
  bike: Bike,
  package: Package,
}

export function CategoryIcon({ icon, ...props }: LucideProps & { icon: string | undefined }) {
  return createElement((icon && ICONS[icon]) || Package, props)
}
