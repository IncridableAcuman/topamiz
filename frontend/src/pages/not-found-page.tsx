import { SearchX } from 'lucide-react'
import { Link } from 'react-router'
import { buttonVariants } from '@/components/ui/button'

export function NotFoundPage() {
  return (
    <section className="mx-auto flex max-w-xl flex-col items-center px-4 py-24 text-center">
      <span className="grid size-14 place-items-center rounded-2xl bg-lost-soft text-lost">
        <SearchX className="size-6" aria-hidden />
      </span>
      <p className="mt-6 text-sm font-semibold text-muted-foreground">404</p>
      <h1 className="mt-1 text-3xl font-bold">Bu sahifa yo‘qolib qolibdi</h1>
      <p className="mt-3 text-muted-foreground">Afsuski, uni hali hech kim topmadi. Manzilni tekshiring yoki bosh sahifaga qayting.</p>
      <Link to="/" className={buttonVariants({ size: 'lg', className: 'mt-8' })}>
        Bosh sahifa
      </Link>
    </section>
  )
}
