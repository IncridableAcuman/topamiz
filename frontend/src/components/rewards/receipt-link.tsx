import { ReceiptText } from 'lucide-react'
import { useTranslation } from 'react-i18next'

/** The payer's fiscal receipt on the tax authority's site (https only, checked by the API). */
export function ReceiptLink({ url }: { url: string }) {
  const { t } = useTranslation()
  return (
    <a
      href={url}
      target="_blank"
      rel="noopener noreferrer"
      className="inline-flex items-center gap-1 text-sm font-medium text-primary hover:underline"
    >
      <ReceiptText className="size-4" aria-hidden />
      {t('payments.receipt')}
    </a>
  )
}
