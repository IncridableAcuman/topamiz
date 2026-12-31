import { Check, Globe } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { buttonVariants } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { LANGUAGES, useLanguage } from '@/i18n'
import { cn } from '@/lib/utils'

/** Header dropdown: O‘zbekcha / Русский / English. */
export function LanguageSwitcher({ className }: { className?: string }) {
  const { t } = useTranslation()
  const { language, setLanguage } = useLanguage()
  const current = LANGUAGES.find((l) => l.code === language) ?? LANGUAGES[0]
  return (
    <DropdownMenu>
      <DropdownMenuTrigger className={cn(buttonVariants({ variant: 'ghost', size: 'lg' }), 'gap-1.5 px-2.5 text-[13px] font-semibold', className)} aria-label={t('language.label')}>
        <Globe className="size-4" aria-hidden />
        <span key={current.code} className="animate-in fade-in-0 slide-in-from-bottom-1 duration-300">
          {current.short}
        </span>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-44">
        {LANGUAGES.map((l) => (
          <DropdownMenuItem key={l.code} lang={l.code} onClick={() => void setLanguage(l.code)} aria-current={l.code === language ? 'true' : undefined}>
            <span className="w-6 text-xs font-semibold text-muted-foreground">{l.short}</span>
            <span className="flex-1">{l.label}</span>
            {l.code === language && <Check className="text-primary" aria-hidden />}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

/** Segmented control for the mobile menu. */
export function LanguageSegmented() {
  const { t } = useTranslation()
  const { language, setLanguage } = useLanguage()
  return (
    <div role="radiogroup" aria-label={t('language.label')} className="grid grid-cols-3 gap-1 rounded-xl bg-muted p-1">
      {LANGUAGES.map((l) => (
        <button
          key={l.code}
          type="button"
          role="radio"
          lang={l.code}
          aria-checked={language === l.code}
          aria-label={l.label}
          onClick={() => void setLanguage(l.code)}
          className={cn(
            'rounded-lg px-2 py-1.5 text-xs font-semibold transition-all',
            language === l.code ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground',
          )}
        >
          {l.short}
        </button>
      ))}
    </div>
  )
}
