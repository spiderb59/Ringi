import { chromium } from '@playwright/test'
import fs from 'node:fs'
import path from 'node:path'

const BASE_URL = process.env.QA_BASE_URL || 'http://localhost:8090'
const MAILPIT_URL = process.env.QA_MAILPIT_URL || 'http://localhost:8026'
const ADMIN_EMAIL = 'admin@qa.local'
const ADMIN_PASSWORD = 'RingiQA-Local-2026!'
const APPLICANT_EMAIL = 'applicant@qa.local'
const VIEWPORT = { width: 1280, height: 800 }

if (BASE_URL.includes(':8080')) {
  throw new Error('docs-screens must run against the isolated QA stack (:8090), never Dev (:8080)')
}

async function fetchOTP(recipient, sinceIds) {
  const deadline = Date.now() + 10_000
  while (Date.now() < deadline) {
    const res = await fetch(
      `${MAILPIT_URL}/api/v1/search?query=${encodeURIComponent(`to:${recipient}`)}`,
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

async function snapshotMailIds(recipient = ADMIN_EMAIL) {
  const res = await fetch(
    `${MAILPIT_URL}/api/v1/search?query=${encodeURIComponent(`to:${recipient}`)}`,
  )
  if (!res.ok) return new Set()
  const body = await res.json()
  return new Set((body.messages ?? []).map((m) => m.ID).filter(Boolean))
}

async function ensureLocale(page, targetLocale) {
  const current = await page.evaluate(() => document.documentElement.lang)
  if (current !== targetLocale) {
    await page.getByTestId('locale-toggle').click()
    await page.waitForFunction((loc) => document.documentElement.lang === loc, targetLocale)
  }
}

async function waitForStable(page) {
  await page.waitForLoadState('networkidle')
  await page.waitForTimeout(250)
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

  // AUTH-01 + SYS-02 default & validation-error states
  await page.goto(`${BASE_URL}/login`)
  await page.getByTestId('login-shell').waitFor({ state: 'visible' })
  await ensureLocale(page, locale)
  await waitForStable(page)
  await page.screenshot({ path: path.join(outUser, 'login.png'), fullPage: false })

  await page.getByTestId('login-submit').click()
  await page.getByTestId('login-error').locator('p').waitFor({ state: 'visible' })
  await waitForStable(page)
  await page.screenshot({ path: path.join(outUser, 'login-error.png'), fullPage: false })

  // Login via QA Mailpit OTP -> AUTH-02
  const beforeIds = await snapshotMailIds()
  await page.locator('#login-email').fill(ADMIN_EMAIL)
  await page.locator('#login-password').fill(ADMIN_PASSWORD)
  await page.getByTestId('login-submit').click()
  await page.getByTestId('two-factor-view').waitFor({ state: 'visible' })
  await ensureLocale(page, locale)
  await waitForStable(page)
  await page.screenshot({ path: path.join(outUser, 'two-factor-email.png'), fullPage: false })

  const otp = await fetchOTP(ADMIN_EMAIL, beforeIds)
  await page.getByTestId('otp-input').fill(otp)
  await page.getByTestId('verify-otp-submit').click()
  await page.getByTestId('authenticated-shell').waitFor({ state: 'visible' })
  // User profile locale overrides localStorage after login; toggle explicitly to match doc locale.
  await ensureLocale(page, locale)
  await waitForStable(page)

  const adminRoutes = [
    ['/admin/departments', 'admin-departments-view', 'departments.png', 'departments-loading'],
    ['/admin/departments/new', 'admin-department-edit-view', 'department-new.png', null],
    ['/admin/departments/tier-labels', 'admin-tier-labels-view', 'tier-labels.png', null],
    ['/admin/users', 'admin-users-view', 'users.png', 'users-loading'],
    ['/admin/users/new', 'admin-user-edit-view', 'user-new.png', null],
    ['/admin/roles', 'admin-roles-view', 'roles.png', 'roles-loading'],
    ['/admin/roles/new', 'admin-role-edit-view', 'role-new.png', null],
    ['/admin/request-types/new', 'admin-request-type-edit-view', 'request-type-new.png', null],
  ]
  for (const [route, testId, file, loadingTestId] of adminRoutes) {
    await page.goto(`${BASE_URL}${route}`)
    await page.getByTestId(testId).waitFor({ state: 'visible' })
    if (loadingTestId) {
      await page
        .getByTestId(loadingTestId)
        .waitFor({ state: 'hidden' })
        .catch(() => {})
    }
    await ensureLocale(page, locale)
    await waitForStable(page)
    await page.screenshot({ path: path.join(outAdmin, file), fullPage: false })
  }

  // ADM-CAT-01 & ADM-CAT-03: create temporary sample request type, capture list + chain builder, then delete.
  const sampleCode = 'DOC_EXPENSE'
  await page.goto(`${BASE_URL}/admin/request-types/new`)
  await page.getByTestId('admin-request-type-edit-view').waitFor({ state: 'visible' })
  await page.getByTestId('rt-input-code').fill(sampleCode)
  await page.getByTestId('rt-input-name-ja').fill('経費申請')
  await page.getByTestId('rt-input-name-en').fill('Expense Request')
  await page.getByTestId('rt-input-desc-ja').fill('業務経費の承認申請')
  await page.getByTestId('rt-input-desc-en').fill('Approval request for business expenses')
  await page.getByTestId('rt-submit').click()
  await page.getByTestId('admin-request-types-view').waitFor({ state: 'visible' })
  await page.getByTestId(`request-type-row-${sampleCode}`).waitFor({ state: 'visible' })
  await ensureLocale(page, locale)
  await waitForStable(page)
  await page.screenshot({ path: path.join(outAdmin, 'request-types.png'), fullPage: false })

  await page.getByTestId(`request-type-chain-${sampleCode}`).click()
  await page.getByTestId('admin-chain-builder-view').waitFor({ state: 'visible' })
  await page.getByTestId('chain-add-step').click()
  await page.getByTestId('chain-step-name-ja-0').fill('課長承認')
  await page.getByTestId('chain-step-name-en-0').fill('Section Chief Approval')
  await page.getByTestId('chain-step-role-0').selectOption('applicant_section_chief')
  await page.getByTestId('chain-add-step').click()
  await page.getByTestId('chain-step-name-ja-1').fill('部長承認')
  await page.getByTestId('chain-step-name-en-1').fill('Department Head Approval')
  await page.getByTestId('chain-step-role-1').selectOption('applicant_department_head')
  await page.getByTestId('chain-step-min-yen-1').fill('100000')
  await ensureLocale(page, locale)
  await waitForStable(page)
  await page.screenshot({ path: path.join(outAdmin, 'chain-builder.png'), fullPage: false })

  // Clean up temporary sample request type so QA stays tidy.
  await page.goto(`${BASE_URL}/admin/request-types`)
  await page.getByTestId(`request-type-delete-${sampleCode}`).click()
  await page.getByTestId('request-type-confirm-delete').click()
  await page.getByTestId(`request-type-row-${sampleCode}`).waitFor({ state: 'hidden' })

  await page.goto(`${BASE_URL}/account/security`)
  await page.getByTestId('account-security-view').waitFor({ state: 'visible' })
  await ensureLocale(page, locale)
  await waitForStable(page)
  await page.screenshot({ path: path.join(outUser, 'account-security.png'), fullPage: false })

  // Restore QA admin profile locale to ja so subsequent runs start cleanly.
  if (locale !== 'ja') {
    await ensureLocale(page, 'ja')
  }
  await context.close()

  // Unit 5 applicant workflow screens (USR-WF-02, USR-WF-03)
  const appContext = await browser.newContext({ viewport: VIEWPORT })
  await appContext.addInitScript((loc) => {
    window.localStorage.setItem('ringi.locale', loc)
  }, locale)
  const appPage = await appContext.newPage()
  const appBeforeIds = await snapshotMailIds(APPLICANT_EMAIL)
  await appPage.goto(`${BASE_URL}/login`)
  await appPage.locator('#login-email').fill(APPLICANT_EMAIL)
  await appPage.locator('#login-password').fill(ADMIN_PASSWORD)
  await appPage.getByTestId('login-submit').click()
  await appPage.getByTestId('two-factor-view').waitFor({ state: 'visible' })
  const appOtp = await fetchOTP(APPLICANT_EMAIL, appBeforeIds)
  await appPage.getByTestId('otp-input').fill(appOtp)
  await appPage.getByTestId('verify-otp-submit').click()
  await appPage.getByTestId('account-security-view').waitFor({ state: 'visible' })
  await ensureLocale(appPage, locale)

  await appPage.goto(`${BASE_URL}/requests`)
  await appPage.getByTestId('requests-list-my').waitFor({ state: 'visible' })
  await waitForStable(appPage)
  await appPage.screenshot({ path: path.join(outUser, 'requests-list.png'), fullPage: false })

  await appPage.goto(`${BASE_URL}/requests/new`)
  await appPage.getByTestId('request-compose-view').waitFor({ state: 'visible' })
  await waitForStable(appPage)
  await appPage.screenshot({ path: path.join(outUser, 'request-compose.png'), fullPage: false })

  if (locale !== 'ja') {
    await ensureLocale(appPage, 'ja')
  }
  await appContext.close()
}

const browser = await chromium.launch()
try {
  await captureLocale(browser, 'ja')
  await captureLocale(browser, 'en')
  console.log('Captured JA/EN screen design screenshots at 1280x800.')
} finally {
  await browser.close()
}
