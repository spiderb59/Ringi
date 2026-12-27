import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { expect, test as base, type Page } from '@playwright/test'
import { extractOTP } from './otp-parser'

export const QA_ADMIN_EMAIL = 'admin@qa.local'
export const QA_APPLICANT_EMAIL = 'applicant@qa.local'
export const QA_PASSWORD = 'RingiQA-Local-2026!'

export interface MailpitMessage {
  ID?: string
  Snippet?: string
}

export interface MailpitMessageDetail {
  ID?: string
  Text?: string
  HTML?: string
}

export interface WorkerQAIdentity {
  workerIndex: number
  email: string
  mailpitBaseURL: string
  snapshotMessageIDs: (recipientEmail?: string) => Promise<Set<string>>
  waitForOTP: (
    recipientEmail?: string,
    timeoutMs?: number,
    excludeIDs?: Set<string>,
  ) => Promise<string>
  waitForNewOTPCandidates: (
    recipientEmail: string,
    excludeIDs: Set<string>,
    timeoutMs?: number,
  ) => Promise<string[]>
}

async function fetchMailpitMessages(
  mailpitBaseURL: string,
  recipient: string,
): Promise<MailpitMessage[]> {
  const res = await fetch(
    `${mailpitBaseURL}/api/v1/search?query=${encodeURIComponent(`to:${recipient}`)}`,
  )
  if (!res.ok) return []
  const body = (await res.json()) as { messages?: MailpitMessage[] }
  return body.messages ?? []
}

async function fetchMailpitMessageDetail(
  mailpitBaseURL: string,
  id: string,
): Promise<MailpitMessageDetail | null> {
  const res = await fetch(`${mailpitBaseURL}/api/v1/message/${encodeURIComponent(id)}`)
  if (!res.ok) return null
  return (await res.json()) as MailpitMessageDetail
}

async function withEmailLoginLock<T>(email: string, fn: () => Promise<T>): Promise<T> {
  const safeName = email.replace(/[^a-zA-Z0-9_-]/g, '_')
  const lockPath = path.join(os.tmpdir(), `ringi-e2e-otp-${safeName}.lock`)
  const deadline = Date.now() + 30_000
  let fd: number | null = null
  while (Date.now() < deadline) {
    try {
      fd = fs.openSync(lockPath, 'wx')
      break
    } catch (err) {
      const code = (err as NodeJS.ErrnoException).code
      if (code !== 'EEXIST') throw err
      // Clean up stale locks from crashed workers (> 30s old).
      try {
        const stat = fs.statSync(lockPath)
        if (Date.now() - stat.mtimeMs > 30_000) {
          fs.unlinkSync(lockPath)
          continue
        }
      } catch {
        continue
      }
      await new Promise((r) => setTimeout(r, 100))
    }
  }
  if (fd === null) {
    throw new Error(`Timed out acquiring E2E login lock for ${email}`)
  }
  try {
    return await fn()
  } finally {
    try {
      fs.closeSync(fd)
    } catch {
      // ignore close error
    }
    try {
      fs.unlinkSync(lockPath)
    } catch {
      // ignore unlink error
    }
  }
}

export async function loginWithEmailOTP(
  page: Page,
  qaWorker: WorkerQAIdentity,
  email: string,
  password: string,
): Promise<void> {
  await withEmailLoginLock(email, async () => {
    const beforeIDs = await qaWorker.snapshotMessageIDs(email)

    await page.goto('/login')
    await expect(page.getByTestId('login-shell')).toBeVisible()
    await page.locator('#login-email').fill(email)
    await page.locator('#login-password').fill(password)
    await page.getByTestId('login-submit').click()

    await expect(page.getByTestId('two-factor-view')).toBeVisible()

    const code = await qaWorker.waitForOTP(email, 10_000, beforeIDs)
    await page.getByTestId('otp-input').fill(code)
    await page.getByTestId('verify-otp-submit').click()
    await expect(page.getByTestId('authenticated-shell')).toBeVisible()
  })
}

export function uniqueSuffix(workerIndex: number): string {
  const rand = Math.random().toString(36).slice(2, 7)
  return `${workerIndex}-${Date.now().toString(36)}-${rand}`
}

export const test = base.extend<object, { qaWorker: WorkerQAIdentity }>({
  qaWorker: [
    // eslint-disable-next-line no-empty-pattern
    async ({}, use, workerInfo) => {
      const idx = workerInfo.parallelIndex
      const email = `worker${idx}@qa.local`
      const mailpitBaseURL = process.env.QA_MAILPIT_URL || 'http://localhost:8026'

      const snapshotMessageIDs = async (recipient = email): Promise<Set<string>> => {
        const msgs = await fetchMailpitMessages(mailpitBaseURL, recipient)
        return new Set(msgs.map((m) => m.ID).filter((id): id is string => Boolean(id)))
      }

      const waitForNewOTPCandidates = async (
        recipient: string,
        excludeIDs: Set<string>,
        timeoutMs = 10_000,
      ): Promise<string[]> => {
        const deadline = Date.now() + timeoutMs
        while (Date.now() < deadline) {
          const msgs = await fetchMailpitMessages(mailpitBaseURL, recipient)
          const codes: string[] = []
          for (const msg of msgs) {
            if (!msg.ID || excludeIDs.has(msg.ID)) continue
            const detail = await fetchMailpitMessageDetail(mailpitBaseURL, msg.ID)
            const code = extractOTP(detail?.Text, detail?.HTML, msg.Snippet)
            if (code) codes.push(code)
          }
          if (codes.length > 0) return codes
          await new Promise((r) => setTimeout(r, 150))
        }
        return []
      }

      const waitForOTP = async (
        recipient = email,
        timeoutMs = 10_000,
        excludeIDs = new Set<string>(),
      ): Promise<string> => {
        const codes = await waitForNewOTPCandidates(recipient, excludeIDs, timeoutMs)
        if (codes.length > 0) return codes[0]
        throw new Error(`Timed out waiting for 6-digit OTP email for ${recipient} in QA Mailpit`)
      }

      await use({
        workerIndex: idx,
        email,
        mailpitBaseURL,
        snapshotMessageIDs,
        waitForOTP,
        waitForNewOTPCandidates,
      })
    },
    { scope: 'worker' },
  ],
})

export { expect }
