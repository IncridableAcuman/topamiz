import { Plus, X } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

/** A small list editor for verification / follow-up questions. */
export function QuestionsEditor({
  value,
  onChange,
  max,
  placeholder,
  idPrefix = 'q',
}: {
  value: string[]
  onChange: (v: string[]) => void
  max: number
  placeholder: string
  idPrefix?: string
}) {
  const { t } = useTranslation()
  return (
    <div className="space-y-2">
      {value.map((q, i) => (
        <div key={i} className="flex animate-in items-center gap-2 fade-in slide-in-from-top-1 duration-200">
          <span className="grid size-7 shrink-0 place-items-center rounded-full bg-secondary text-xs font-semibold text-secondary-foreground">{i + 1}</span>
          <Input
            id={`${idPrefix}-${i}`}
            aria-label={`${i + 1}`}
            value={q}
            maxLength={200}
            placeholder={placeholder}
            onChange={(e) => onChange(value.map((x, j) => (j === i ? e.target.value : x)))}
            className="bg-card"
          />
          <Button type="button" variant="ghost" size="icon" aria-label={t('claims.removeQuestion')} onClick={() => onChange(value.filter((_, j) => j !== i))}>
            <X aria-hidden />
          </Button>
        </div>
      ))}
      {value.length < max && (
        <Button type="button" variant="outline" size="sm" onClick={() => onChange([...value, ''])}>
          <Plus aria-hidden /> {t('claims.addQuestion')}
        </Button>
      )}
    </div>
  )
}
