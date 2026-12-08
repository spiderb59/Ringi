import { expect, test as base } from '@playwright/test'

export interface WorkerQAIdentity {
  workerIndex: number
  email: string
  mailpitBaseURL: string
  waitForOTP: (recipientEmail?: string, timeoutMs?: number) => Promise<string>
}

export const test = base.extend<object, { qaWorker: WorkerQAIdentity }>({
  qaWorker: [
    async ({}, use, workerInfo) => {
      const idx = workerInfo.parallelIndex
      const email = `worker${idx}@qa.local`
      const mailpitBaseURL = process.env.QA_MAILPIT_URL || 'http://localhost:8026'

      const waitForOTP = async (recipient = email, timeoutMs = 10_000): Promise<string> => {
        const deadline = Date.now() + timeoutMs
        while (Date.now() < deadline) {
          const res = await fetch(
            `${mailpitBaseURL}/api/v1/search?query=${encodeURIComponent(`to:${recipient}`)}`,
          )
          if (res.ok) {
            const body = (await res.json()) as { messages?: Array<{ Snippet?: string }> }
            const snippet = body.messages?.[0]?.Snippet ?? ''
            const match = snippet.match(/\b(\d{6})\b/)
            if (match) {
              return match[1]
            }
          }
          await new Promise((r) => setTimeout(r, 150))
        }
        throw new Error(`Timed out waiting for 6-digit OTP email for ${recipient} in QA Mailpit`)
      }

      await use({
        workerIndex: idx,
        email,
        mailpitBaseURL,
        waitForOTP,
      })
    },
    { scope: 'worker' },
  ],
})

export { expect }
