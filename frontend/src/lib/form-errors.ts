import type { FieldValues, Path, UseFormSetError } from 'react-hook-form'
import i18n from '@/i18n'
import { ApiError } from './api'

/**
 * Copies field errors from an API validation response onto the form.
 * Returns the message to show above the form when the error is not
 * field-specific (or null if every message landed on a field).
 */
export function applyServerErrors<T extends FieldValues>(err: unknown, setError: UseFormSetError<T>, fields: readonly Path<T>[]): string | null {
  if (!(err instanceof ApiError)) return i18n.t('errors.unexpected')
  let unmatched = !err.fields
  if (err.fields) {
    for (const [name, message] of Object.entries(err.fields)) {
      if ((fields as readonly string[]).includes(name)) setError(name as Path<T>, { type: 'server', message })
      else unmatched = true
    }
  }
  return unmatched ? err.message : null
}
