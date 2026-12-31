import { useQueryClient } from '@tanstack/react-query'
import { AlertCircle, ArrowLeft, Check, CheckCheck, Flag, Handshake, Loader2, Lock, MessagesSquare, MoreVertical, SendHorizontal, ShieldAlert } from 'lucide-react'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'
import { Choice, Note, Shell } from '@/components/claims/claim-dialogs'
import { messageText } from '@/components/messaging/system-text'
import { EmptyState } from '@/components/empty-state'
import { Button, buttonVariants } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { UserAvatar } from '@/features/auth/user-avatar'
import { catchUp, discardFailed, loadOlder, useConversation, useMarkConversationRead, useReportMessage, useSendMessage, useThread } from '@/features/messaging/hooks'
import { type Conversation, MAX_BODY, type Message, REPORT_REASONS, type ReportReason, findExternalContact } from '@/features/messaging/types'
import { useRealtimeStore } from '@/features/realtime/store'
import { useLanguage } from '@/i18n'
import { ApiError } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import { cn } from '@/lib/utils'

const FALLBACK_POLL_MS = 15_000

export function ConversationPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const conv = useConversation(id)
  if (conv.isPending) {
    return (
      <section className="mx-auto max-w-3xl space-y-4 px-4 py-8 sm:px-6">
        <Skeleton className="h-16 rounded-2xl" />
        <Skeleton className="h-96 rounded-2xl" />
      </section>
    )
  }
  if (conv.isError || !conv.data) {
    const missing = conv.error instanceof ApiError && (conv.error.status === 404 || conv.error.status === 400)
    return (
      <section className="mx-auto max-w-3xl px-4 py-16 sm:px-6">
        <EmptyState icon={MessagesSquare} title={missing ? t('chat.notFound') : t('chat.loadError')} hint={missing ? t('chat.notFoundHint') : undefined}>
          <Link to="/messages" className={buttonVariants({ size: 'lg' })}>
            {t('chat.back')}
          </Link>
        </EmptyState>
      </section>
    )
  }
  return <Thread c={conv.data} />
}

function Thread({ c }: { c: Conversation }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const thread = useThread(c.id)
  const live = useRealtimeStore((s) => s.connected)
  const { mutate: markRead } = useMarkConversationRead(c.id)
  const scroller = useRef<HTMLDivElement>(null)
  const stick = useRef(true)
  const marked = useRef(0)
  const [loadingOlder, setLoadingOlder] = useState(false)
  const [reporting, setReporting] = useState<Message | null>(null)
  const items = thread.data?.items ?? []
  const name = c.other?.display_name ?? t('chat.unknownUser')

  // Without a live connection, catch up periodically.
  useEffect(() => {
    if (live) return
    const timer = setInterval(() => void catchUp(qc, c.id).catch(() => undefined), FALLBACK_POLL_MS)
    return () => clearInterval(timer)
  }, [live, qc, c.id])

  // Mark the other party's newest message read while the page is visible.
  const lastTheirs = [...items].reverse().find((m) => !m.mine && !m.pending && !m.failed)?.id ?? 0
  const lastStored = [...items].reverse().find((m) => !m.pending && !m.failed)?.id ?? 0
  useEffect(() => {
    const mark = () => {
      if (document.visibilityState !== 'visible' || lastTheirs <= marked.current) return
      marked.current = lastTheirs
      markRead(lastStored)
    }
    mark()
    document.addEventListener('visibilitychange', mark)
    return () => document.removeEventListener('visibilitychange', mark)
  }, [lastTheirs, lastStored, markRead])

  // Stay at the bottom when new messages arrive, unless the user scrolled up.
  useLayoutEffect(() => {
    const el = scroller.current
    if (el && stick.current) el.scrollTop = el.scrollHeight
  }, [items.length])

  async function older() {
    const el = scroller.current
    const before = el?.scrollHeight ?? 0
    setLoadingOlder(true)
    stick.current = false
    try {
      await loadOlder(qc, c.id)
      requestAnimationFrame(() => {
        if (el) el.scrollTop += el.scrollHeight - before
      })
    } catch (e) {
      toast.error((e as Error).message)
    } finally {
      setLoadingOlder(false)
    }
  }

  // The newest of my stored messages shows whether the other side read it.
  const myLast = [...items].reverse().find((m) => m.mine && !m.pending && !m.failed)

  return (
    <section className="mx-auto flex h-[calc(100dvh-4rem)] max-w-3xl flex-col px-0 sm:px-6 sm:py-4">
      <header className="flex items-center gap-3 border-b bg-background px-4 py-3 sm:rounded-t-2xl sm:border sm:bg-card">
        <Link to="/messages" aria-label={t('chat.back')} className={buttonVariants({ variant: 'ghost', size: 'icon' })}>
          <ArrowLeft aria-hidden />
        </Link>
        <UserAvatar user={{ full_name: name, avatar_url: c.other?.avatar_url ?? null }} className="size-10" />
        <div className="min-w-0 flex-1">
          <h1 className="truncate font-semibold">{name}</h1>
          <p className="truncate text-xs text-muted-foreground">
            {t(c.role === 'owner' ? 'chat.withFinder' : 'chat.withOwner')} · {c.listing?.title}
          </p>
        </div>
        <Link to={`/claims/${c.claim_id}`} className={cn(buttonVariants({ variant: 'outline', size: 'sm' }), 'shrink-0')}>
          <Handshake aria-hidden /> <span className="hidden sm:inline">{t('chat.openClaim')}</span>
        </Link>
      </header>

      <div
        ref={scroller}
        role="log"
        aria-live="polite"
        aria-label={t('chat.chatTitle')}
        onScroll={(e) => {
          const el = e.currentTarget
          stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80
        }}
        className="flex-1 space-y-2 overflow-y-auto bg-muted/30 px-4 py-4 sm:border-x"
      >
        {thread.isPending ? (
          <div className="space-y-3">
            <Skeleton className="h-10 w-2/3 rounded-2xl" />
            <Skeleton className="ml-auto h-10 w-1/2 rounded-2xl" />
          </div>
        ) : (
          <>
            {thread.data?.has_more && (
              <div className="flex justify-center">
                <Button variant="ghost" size="sm" disabled={loadingOlder} onClick={older}>
                  {loadingOlder && <Loader2 className="animate-spin" aria-hidden />}
                  {t('chat.loadOlder')}
                </Button>
              </div>
            )}
            <p className="mx-auto max-w-md rounded-xl bg-card px-3 py-2 text-center text-xs text-muted-foreground shadow-xs">{t('chat.chatLead')}</p>
            {items.length === 0 && <p className="py-6 text-center text-sm text-muted-foreground">{t('chat.noMessages')}</p>}
            {items.map((m) => (
              <Bubble key={m.client_id && (m.pending || m.failed) ? `c:${m.client_id}` : m.id} m={m} c={c} receipt={m === myLast} onReport={() => setReporting(m)} />
            ))}
          </>
        )}
      </div>

      {c.status === 'closed' ? (
        <p role="status" className="flex items-start gap-2 border-t bg-muted px-4 py-3 text-sm text-muted-foreground sm:rounded-b-2xl sm:border">
          <Lock className="mt-0.5 size-4 shrink-0" aria-hidden /> {t('chat.closed')}
        </p>
      ) : (
        <Composer c={c} onSent={() => (stick.current = true)} />
      )}
      <ReportDialog message={reporting} onClose={() => setReporting(null)} />
    </section>
  )
}

function Bubble({ m, c, receipt, onReport }: { m: Message; c: Conversation; receipt: boolean; onReport: () => void }) {
  const { t } = useTranslation()
  const { language } = useLanguage()
  const qc = useQueryClient()
  const send = useSendMessage(c.id)
  if (m.kind === 'system') {
    return (
      <p className="py-1 text-center">
        <span className="inline-block rounded-full bg-secondary px-3 py-1 text-xs font-medium text-secondary-foreground">{messageText(t, m)}</span>
      </p>
    )
  }
  const read = receipt && c.other_read_id >= m.id
  return (
    <div className={cn('group flex items-end gap-1', m.mine ? 'justify-end' : 'justify-start')}>
      {!m.mine && (
        <DropdownMenu>
          <DropdownMenuTrigger
            className="order-last grid size-7 shrink-0 place-items-center rounded-full text-muted-foreground opacity-60 outline-none transition hover:bg-muted hover:opacity-100 focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring/50"
            aria-label={t('chat.messageActions')}
          >
            <MoreVertical className="size-4" aria-hidden />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start">
            <DropdownMenuItem onClick={onReport}>
              <Flag aria-hidden /> {t('chat.report')}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      )}
      <div className={cn('max-w-[80%] sm:max-w-[70%]', m.mine && 'items-end')}>
        <div
          className={cn(
            'whitespace-pre-wrap break-words rounded-2xl px-3.5 py-2 text-sm shadow-xs',
            m.mine ? 'rounded-br-md bg-primary text-primary-foreground' : 'rounded-bl-md bg-card',
            m.pending && 'opacity-70',
            m.failed && 'bg-destructive/10 text-foreground ring-1 ring-destructive/40',
          )}
        >
          {m.body}
        </div>
        {m.contact_warning && (
          <p className={cn('mt-1 flex items-start gap-1 px-1 text-[11px] text-amber-700 dark:text-amber-300', m.mine && 'justify-end')}>
            <ShieldAlert className="mt-px size-3 shrink-0" aria-hidden /> {t(m.mine ? 'chat.contactWarningMine' : 'chat.contactWarningOther')}
          </p>
        )}
        <p className={cn('mt-0.5 flex items-center gap-1 px-1 text-[11px] text-muted-foreground', m.mine && 'justify-end')}>
          {m.failed ? (
            <span className="flex flex-wrap items-center gap-2 text-destructive">
              <AlertCircle className="size-3" aria-hidden /> {t('chat.failed')}
              <button type="button" className="font-medium underline" onClick={() => send.mutate({ body: m.body, clientId: m.client_id! })}>
                {t('chat.retry')}
              </button>
              <button type="button" className="underline" onClick={() => discardFailed(qc, c.id, m.client_id!)}>
                {t('chat.discard')}
              </button>
            </span>
          ) : m.pending ? (
            <Loader2 className="size-3 animate-spin" aria-hidden />
          ) : (
            <>
              {formatDateTime(new Date(m.created_at), language)}
              {receipt &&
                (read ? (
                  <span className="inline-flex items-center gap-0.5 text-primary">
                    <CheckCheck className="size-3.5" aria-hidden /> {t('chat.read')}
                  </span>
                ) : (
                  <span className="inline-flex items-center gap-0.5">
                    <Check className="size-3.5" aria-hidden /> {t('chat.sent')}
                  </span>
                ))}
            </>
          )}
        </p>
      </div>
    </div>
  )
}

function Composer({ c, onSent }: { c: Conversation; onSent: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const send = useSendMessage(c.id)
  const [body, setBody] = useState('')
  const [error, setError] = useState<string | null>(null)
  const area = useRef<HTMLTextAreaElement>(null)
  const text = body.trim()
  const external = findExternalContact(text)

  useLayoutEffect(() => {
    const el = area.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = `${Math.min(el.scrollHeight, 160)}px`
  }, [body])

  function submit() {
    if (!text || text.length > MAX_BODY) return
    setError(null)
    onSent()
    const clientId = crypto.randomUUID()
    const draft = body
    setBody('')
    send.mutate(
      { body: text, clientId },
      {
        onError: (err) => {
          // Refused by the rules (422): give the text back to fix it.
          if (err instanceof ApiError && err.status === 422) {
            discardFailed(qc, c.id, clientId)
            setBody(draft)
            setError(err.fields ? Object.values(err.fields)[0] : err.message)
          }
        },
      },
    )
  }
  return (
    <form
      className="border-t bg-background px-4 py-3 sm:rounded-b-2xl sm:border sm:bg-card"
      onSubmit={(e) => {
        e.preventDefault()
        submit()
      }}
    >
      {error && (
        <p role="alert" className="mb-2 flex items-start gap-2 rounded-lg bg-destructive/10 px-3 py-2 text-sm text-destructive">
          <ShieldAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
        </p>
      )}
      {external && !error && (
        <p role="status" className="mb-2 flex items-start gap-2 rounded-lg bg-amber-500/10 px-3 py-2 text-sm text-amber-800 dark:text-amber-200">
          <ShieldAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {t('chat.contactTyping')}
        </p>
      )}
      <div className="flex items-end gap-2">
        <Textarea
          ref={area}
          rows={1}
          aria-label={t('chat.messageLabel')}
          placeholder={t('chat.placeholder')}
          value={body}
          maxLength={MAX_BODY + 200}
          aria-invalid={!!error || text.length > MAX_BODY}
          aria-describedby="chat-rule"
          onChange={(e) => {
            setBody(e.target.value)
            if (error) setError(null)
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
              e.preventDefault()
              submit()
            }
          }}
          className="max-h-40 min-h-10 flex-1 resize-none bg-card"
        />
        <Button type="submit" size="icon-lg" aria-label={t('chat.send')} disabled={!text || text.length > MAX_BODY}>
          <SendHorizontal aria-hidden />
        </Button>
      </div>
      <p id="chat-rule" className="mt-1.5 flex flex-wrap justify-between gap-x-3 text-[11px] text-muted-foreground">
        <span>{t('chat.rule')}</span>
        {text.length > MAX_BODY - 200 ? (
          <span className={cn('tabular-nums', text.length > MAX_BODY && 'text-destructive')}>
            {text.length}/{MAX_BODY}
          </span>
        ) : (
          <span className="hidden sm:inline">{t('chat.enterHint')}</span>
        )}
      </p>
    </form>
  )
}

function ReportDialog({ message, onClose }: { message: Message | null; onClose: () => void }) {
  const { t } = useTranslation()
  const m = useReportMessage()
  const [reason, setReason] = useState<ReportReason>('off_platform')
  const [note, setNote] = useState('')
  return (
    <Shell
      open={!!message}
      onOpenChange={(o) => !o && onClose()}
      title={t('chat.reportTitle')}
      lead={t('chat.reportLead')}
      action={t('chat.reportSend')}
      cancel={t('chat.cancel')}
      busy={m.isPending}
      onConfirm={() =>
        message &&
        m.mutate(
          { id: message.id, reason, ...(note.trim() ? { note: note.trim() } : {}) },
          {
            onSuccess: () => {
              toast.success(t('chat.reportDone'))
              setNote('')
              onClose()
            },
            onError: (e) => toast.error(e.message),
          },
        )
      }
    >
      <Choice name="report-reason" label={t('chat.reportReason')} value={reason} onChange={setReason} options={REPORT_REASONS.map((r) => [r, t(`chat.reason_${r}`)])} />
      <Note id="report-note" label={t('chat.reportNote')} value={note} onChange={setNote} rows={2} />
    </Shell>
  )
}
