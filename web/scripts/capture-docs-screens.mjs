import { chromium } from '@playwright/test'
import fs from 'node:fs'
import path from 'node:path'

const BASE_URL = process.env.QA_BASE_URL || 'http://localhost:8090'
const MAILPIT_URL = process.env.QA_MAILPIT_URL || 'http://localhost:8026'
const ADMIN_EMAIL = 'admin@qa.local'
const ADMIN_PASSWORD = 'RingiQA-Local-2026!'
const VIEWPORT = { width: 1280, height: 800 }

if (BASE_URL.includes(':8080')) {
  throw new Error('docs-screens must run against the isolated QA stack (:8090), never Dev (:8080)')
}

async function fetchOTP(sinceIds) {
  const deadline = Date.now() + 10_000
  while (Date.now() < deadline) {
    const res = await fetch(
      `${MAILPIT_URL}/api/v1/search?query=${encodeURIComponent(`to:${ADMIN_EMAIL}`)}`,
    )
    if (res.ok) {
      const body = await res.json()
      for (const msg of body.messages ?? []) {
        if (!msg.ID || sinceIds.has(msg.ID)) continue
        const detail = await (await fetch(`${MAILPIT_URL}/api/v1/message/${msg.ID}`)).json()
        const raw = `${detail.Text ?? ''}\n${detail.HTML ?? ''}\n${msg.Snippet ?? ''}`
        const m = raw.match(/\b(\d{6})\b/)
        if (m) return m[1]
      }
    }
    await new Promise((r) => setTimeout(r, 150))
  }
  throw new Error('Timed out waiting for QA OTP email')
}

async function snapshotMailIds() {
  const res = await fetch(
    `${MAILPIT_URL}/api/v1/search?query=${encodeURIComponent(`to:${ADMIN_EMAIL}`)}`,
  )
  if (!res.ok) return new Set()
  const body = await res.json()
  return new Set((body.messages ?? []).map((m) => m.ID).filter(Boolean))
}

async function captureLocale(browser, locale) {
  const docLocale = locale === 'ja' ? 'jp' : 'en'
  const outUser = path.resolve('..', 'docs', docLocale, 'screens', 'user', 'images')
  const outAdmin = path.resolve('..', 'docs', docLocale, 'screens', 'admin', 'images')
  fs.mkdirSync(outUser, { recursive: true })
  fs.mkdirSync(outAdmin, { recursive: true })

  const context = await browser.newContext({ viewport: VIEWPORT })
  await context.addInitScript((loc) => {
    window.localStorage.setItem('ringi.locale', loc)
  }, locale)
  const page = await context.newPage()

  // AUTH-01 default + validation error
  await page.goto(`${BASE_URL}/login`)
  await page.getByTestId('login-shell').waitFor({ state: 'visible' })
  await page.screenshot({ path: path.join(outUser, 'login.png'), fullPage: false })
  await page.getByTestId('login-submit').click()
  await page.getByTestId('login-error').waitFor({ state: 'visible' })
  await page.screenshot({ path: path.join(outUser, 'login-error.png'), fullPage: false })

  // Login via QA Mailpit OTP
  const beforeIds = await snapshotMailIds()
  await page.locator('#login-email').fill(ADMIN_EMAIL)
  await page.locator('#login-password').fill(ADMIN_PASSWORD)
  await page.getByTestId('login-submit').click()
  await page.getByTestId('two-factor-view').waitFor({ state: 'visible' })
  await page.screenshot({ path: path.join(outUser, 'two-factor-email.png'), fullPage: false })

  const otp = await fetchOTP(beforeIds)
  await page.getByTestId('otp-input').fill(otp)
  await page.getByTestId('verify-otp-submit').click()
  await page.getByTestId('authenticated-shell').waitFor({ state: 'visible' })

  const adminRoutes = [
    ['/admin/departments', 'admin-departments-view', 'departments.png'],
    ['/admin/departments/new', 'admin-department-edit-view', 'department-new.png'],
    ['/admin/departments/tier-labels', 'admin-tier-labels-view', 'tier-labels.png'],
    ['/admin/users', 'admin-users-view', 'users.png'],
    ['/admin/users/new', 'admin-user-edit-view', 'user-new.png'],
    ['/admin/roles', 'admin-roles-view', 'roles.png'],
    ['/admin/roles/new', 'admin-role-edit-view', 'role-new.png'],
  ]
  for (const [route, testId, file] of adminRoutes) {
    await page.goto(`${BASE_URL}${route}`)
    await page.getByTestId(testId).waitFor({ state: 'visible' })
    await page.screenshot({ path: path.join(outAdmin, file), fullPage: false })
  }

  await page.goto(`${BASE_URL}/account/security`)
  await page.getByTestId('account-security-view').waitFor({ state: 'visible' })
  await page.screenshot({ path: path.join(outUser, 'account-security.png'), fullPage: false })

  await context.close()
}

const browser = await chromium.launch()
try {
  await captureLocale(browser, 'ja')
  await captureLocale(browser, 'en')
  console.log('Captured JA/EN screen design screenshots at 1280x800.')
} finally {
  await browser.close()
}
