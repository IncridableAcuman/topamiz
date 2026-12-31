import { Menu, Plus } from 'lucide-react'
import { useState } from 'react'
import { Link, NavLink } from 'react-router'
import { buttonVariants } from '@/components/ui/button'
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet'
import { cn } from '@/lib/utils'
import { Logo } from './logo'
import { NAV_ITEMS } from './nav-items'

const navLinkClass = ({ isActive }: { isActive: boolean }) =>
  cn(
    'rounded-md px-3 py-2 text-sm font-medium transition-colors hover:text-foreground',
    isActive ? 'text-foreground' : 'text-muted-foreground',
  )

export function SiteHeader() {
  const [open, setOpen] = useState(false)

  return (
    <header className="sticky top-0 z-40 border-b border-border/70 bg-background/85 backdrop-blur supports-backdrop-filter:bg-background/70">
      <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-3 focus:rounded-md focus:bg-primary focus:px-3 focus:py-2 focus:text-primary-foreground">
        Asosiy qismga o'tish
      </a>
      <div className="mx-auto flex h-16 max-w-6xl items-center gap-4 px-4 sm:px-6">
        <Logo />

        <nav aria-label="Asosiy menyu" className="ml-6 hidden items-center gap-1 md:flex">
          {NAV_ITEMS.map((item) => (
            <NavLink key={item.to} to={item.to} className={(s) => navLinkClass({ isActive: s.isActive && !item.to.includes('#') })} end>
              {item.label}
            </NavLink>
          ))}
        </nav>

        <div className="ml-auto hidden items-center gap-2 md:flex">
          <Link to="/login" className={buttonVariants({ variant: 'ghost', size: 'lg' })}>
            Kirish
          </Link>
          <Link to="/post" className={cn(buttonVariants({ size: 'lg' }), 'px-3.5')}>
            <Plus aria-hidden /> E'lon berish
          </Link>
        </div>

        <Sheet open={open} onOpenChange={setOpen}>
          <SheetTrigger className={cn(buttonVariants({ variant: 'ghost', size: 'icon-lg' }), 'ml-auto md:hidden')} aria-label="Menyuni ochish">
            <Menu aria-hidden />
          </SheetTrigger>
          <SheetContent side="right" className="w-72">
            <SheetHeader>
              <SheetTitle className="sr-only">Menyu</SheetTitle>
              <Logo />
            </SheetHeader>
            <nav aria-label="Mobil menyu" className="flex flex-col gap-1 px-4">
              {NAV_ITEMS.map((item) => (
                <NavLink key={item.to} to={item.to} className={(s) => navLinkClass({ isActive: s.isActive && !item.to.includes('#') })} onClick={() => setOpen(false)} end>
                  {item.label}
                </NavLink>
              ))}
            </nav>
            <div className="mt-auto flex flex-col gap-2 p-4">
              <Link to="/post" onClick={() => setOpen(false)} className={buttonVariants({ size: 'lg' })}>
                <Plus aria-hidden /> E'lon berish
              </Link>
              <Link to="/login" onClick={() => setOpen(false)} className={buttonVariants({ variant: 'outline', size: 'lg' })}>
                Kirish
              </Link>
            </div>
          </SheetContent>
        </Sheet>
      </div>
    </header>
  )
}
