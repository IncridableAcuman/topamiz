import type { APIRequestContext } from '@playwright/test'

const MAILPIT = process.env.MAILPIT_URL ?? 'http://localhost:8025'

/** Waits for the newest email to `to` whose subject matches and returns the ?token= value. */
export async function tokenFromMail(request: APIRequestContext, to: string, subject: RegExp): Promise<string> {
  for (let i = 0; i < 40; i++) {
    const res = await request.get(`${MAILPIT}/api/v1/search`, { params: { query: `to:"${to}"`, limit: '10' } })
    const { messages = [] } = (await res.json()) as { messages?: { ID: string; Subject: string }[] }
    const msg = messages.find((m) => subject.test(m.Subject))
    if (msg) {
      const full = (await (await request.get(`${MAILPIT}/api/v1/message/${msg.ID}`)).json()) as { Text: string }
      const m = full.Text.match(/token=([A-Za-z0-9_-]{43})/)
      if (m) return m[1]
    }
    await new Promise((r) => setTimeout(r, 250))
  }
  throw new Error(`No email "${subject}" for ${to}`)
}
