/** aria-describedby value matching the ids rendered by <Field>. */
export function describedBy(id: string, error?: string, hasHint = false) {
  if (error) return `${id}-error`
  return hasHint ? `${id}-hint` : undefined
}
