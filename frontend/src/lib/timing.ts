/** Animation/UX timings shrink to almost nothing under Vitest. */
export const TIME_SCALE = import.meta.env.MODE === 'test' ? 0.01 : 1

export const sleep = (ms: number) => new Promise<void>((r) => setTimeout(r, ms * TIME_SCALE))

/**
 * Resolves (or rejects) no sooner than `ms`. Auth requests can finish in a
 * few dozen milliseconds; a spinner that flashes for one frame reads as a
 * glitch, so the button state is held long enough to be seen.
 */
export async function atLeast<T>(p: Promise<T>, ms: number): Promise<T> {
  const [res] = await Promise.allSettled([p, sleep(ms)])
  if (res.status === 'rejected') throw res.reason
  return res.value
}
