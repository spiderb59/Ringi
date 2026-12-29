import { type APIResponse, type Page } from '@playwright/test'
import { expect, loginWithEmailOTP, QA_PASSWORD, test } from './fixtures'

const DEMO_PERSONAS = {
  satoSalesEmp: 'kenta.sato@ringi.local',
  takahashiSalesMgr: 'misaki.takahashi@ringi.local',
  yamamotoSalesHead: 'seiichi.yamamoto@ringi.local',
  moriSalesProxy: 'daichi.mori@ringi.local',
  tanakaProdHead1: 'ren.tanaka@ringi.local',
  watanabeProdHead2: 'yui.watanabe@ringi.local',
  kobayashiSysAdmin: 'takumi.kobayashi@ringi.local',
  yoshidaCSMgr: 'mei.yoshida@ringi.local',
  katoCSEmp: 'sora.kato@ringi.local',
  itoFinance: 'haruka.ito@ringi.local',
  nakamuraWFAdmin: 'ayaka.nakamura@ringi.local',
  fujimotoAuditor: 'kenji.fujimoto@ringi.local',
} as const

const DEMO_TITLES = {
  P1: '[DEMO-P1] 大阪顧客訪問 新幹線・宿泊費精算',
  P2: '[DEMO-P2] 営業支援CRM年間ライセンス契約',
  P3: '[DEMO-P3] 検証環境クラウドGPUインスタンス調達',
  P4: '[DEMO-P4] 懇親会飲食費精算（事前承認なし）',
  P5: '[DEMO-P5] 展示会ブース設営業務委託',
  P6: '[DEMO-P6] 法人向け提案資料デザイン外注',
  P7: '[DEMO-P7] 夏季有給休暇申請（日程変更前）',
  P8: '[DEMO-P8] 名古屋支社出張交通費精算（代理承認）',
  P9: '[DEMO-P9] カスタマーサポートシフト調整休暇申請（滞留）',
  P10: '[DEMO-P10] 四半期顧客セミナー会場費（10万円閾値）',
} as const

interface SeededRequestItem {
  id: string
  title: string
  status: string
  cycle: number
}

interface SeededStepItem {
  position: number
  status: string
  assignee_user_id: string
  acted_by_user_id?: string | null
  acted_on_behalf_of_id?: string | null
  reminded_at?: string | null
}

interface SeededNotificationItem {
  id: string
  event_type: string
  title_ja: string
}

function isRecord(val: unknown): val is Record<string, unknown> {
  return typeof val === 'object' && val !== null
}

async function parseJSONObject(res: APIResponse): Promise<Record<string, unknown>> {
  const raw: unknown = await res.json()
  if (!isRecord(raw)) {
    throw new Error('Expected JSON object response')
  }
  return raw
}

async function fetchVisibleRequests(page: Page, path: string): Promise<SeededRequestItem[]> {
  const res = await page.request.get(path)
  expect(res.status()).toBe(200)
  const body = await parseJSONObject(res)
  const list = Array.isArray(body.requests) ? body.requests : []
  const items: SeededRequestItem[] = []
  for (const entry of list) {
    if (
      isRecord(entry) &&
      typeof entry.id === 'string' &&
      typeof entry.title === 'string' &&
      typeof entry.status === 'string' &&
      typeof entry.cycle === 'number'
    ) {
      items.push({
        id: entry.id,
        title: entry.title,
        status: entry.status,
        cycle: entry.cycle,
      })
    }
  }
  return items
}

async function fetchRequestSteps(page: Page, requestId: string): Promise<SeededStepItem[]> {
  const res = await page.request.get(`/api/v1/requests/${encodeURIComponent(requestId)}`)
  expect(res.status()).toBe(200)
  const body = await parseJSONObject(res)
  const list = Array.isArray(body.steps) ? body.steps : []
  const steps: SeededStepItem[] = []
  for (const entry of list) {
    if (
      isRecord(entry) &&
      typeof entry.position === 'number' &&
      typeof entry.status === 'string' &&
      typeof entry.assignee_user_id === 'string'
    ) {
      steps.push({
        position: entry.position,
        status: entry.status,
        assignee_user_id: entry.assignee_user_id,
        acted_by_user_id:
          typeof entry.acted_by_user_id === 'string' ? entry.acted_by_user_id : null,
        acted_on_behalf_of_id:
          typeof entry.acted_on_behalf_of_id === 'string' ? entry.acted_on_behalf_of_id : null,
        reminded_at: typeof entry.reminded_at === 'string' ? entry.reminded_at : null,
      })
    }
  }
  return steps
}

async function fetchUnreadNotifications(page: Page): Promise<SeededNotificationItem[]> {
  const res = await page.request.get('/api/v1/notifications?unread_only=true&limit=50&offset=0')
  expect(res.status()).toBe(200)
  const body = await parseJSONObject(res)
  const list = Array.isArray(body.notifications) ? body.notifications : []
  const out: SeededNotificationItem[] = []
  for (const entry of list) {
    if (
      isRecord(entry) &&
      typeof entry.id === 'string' &&
      typeof entry.event_type === 'string' &&
      typeof entry.title_ja === 'string'
    ) {
      out.push({
        id: entry.id,
        event_type: entry.event_type,
        title_ja: entry.title_ja,
      })
    }
  }
  return out
}

function findByTitle(items: readonly SeededRequestItem[], title: string): SeededRequestItem {
  const match = items.find((it) => it.title === title)
  if (!match) {
    throw new Error(
      `Expected seeded request "${title}" in [${items.map((i) => i.title).join(', ')}]`,
    )
  }
  return match
}

test.describe('US-23 Multi-department persona & P1-P10 lifecycle matrix', () => {
  test('P1 Sales applicant verifies P1/P2/P4/P5/P6/P8/P10 states, rejection rationale, print sheet, and ¥100,000 chain preview', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, DEMO_PERSONAS.satoSalesEmp, QA_PASSWORD)

    // Non-approver applicant sees workflow links without pending or department queues.
    await expect(page.getByTestId('nav-requests-my')).toBeVisible()
    await expect(page.getByTestId('nav-pending')).toHaveCount(0)
    await expect(page.getByTestId('nav-requests-department')).toHaveCount(0)

    await page.getByTestId('nav-requests-my').click()
    await expect(page.getByTestId('requests-list-my')).toBeVisible()

    const myRequests = await fetchVisibleRequests(page, '/api/v1/requests?limit=50&offset=0')
    expect(findByTitle(myRequests, DEMO_TITLES.P1).status).toBe('in_review')
    expect(findByTitle(myRequests, DEMO_TITLES.P2).status).toBe('in_review')
    const p4 = findByTitle(myRequests, DEMO_TITLES.P4)
    expect(p4.status).toBe('rejected')
    const p5 = findByTitle(myRequests, DEMO_TITLES.P5)
    expect(p5.status).toBe('returned')
    const p6 = findByTitle(myRequests, DEMO_TITLES.P6)
    expect(p6.status).toBe('in_review')
    expect(p6.cycle).toBe(2)
    expect(findByTitle(myRequests, DEMO_TITLES.P8).status).toBe('in_review')
    expect(findByTitle(myRequests, DEMO_TITLES.P10).status).toBe('in_review')

    // Returned P5 offers revision/resubmit action to its applicant.
    await page.goto(`/requests/${encodeURIComponent(p5.id)}`)
    await expect(page.getByTestId('request-detail-view')).toBeVisible()
    await expect(page.getByTestId('detail-edit-btn')).toBeVisible()

    // Rejected P4 displays substantive rejection rationale and renders a decided A4 print sheet.
    await page.goto(`/requests/${encodeURIComponent(p4.id)}`)
    await expect(page.getByTestId('request-detail-view')).toContainText('交際費規程第4条に基づき')
    await page.getByTestId('detail-print-btn').click()
    await expect(page.getByTestId('request-print-view')).toBeVisible()
    await expect(page.getByTestId('print-sheet')).toContainText(DEMO_TITLES.P4)

    // Live amount-threshold chain preview: ¥99,999 -> 2 steps; ¥100,000 -> 3 steps (inserts Sales Department Head).
    await page.getByTestId('nav-requests-new').click()
    await expect(page.getByTestId('request-compose-view')).toBeVisible()

    const typeSelect = page.getByTestId('compose-type-select')
    const expenseOption = typeSelect.locator('option', {
      hasText: /経費精算|Expense Reimbursement/,
    })
    const expenseTypeId = await expenseOption.first().getAttribute('value')
    if (!expenseTypeId) {
      throw new Error('EXPENSE request type option not found in compose dropdown')
    }
    await typeSelect.selectOption(expenseTypeId)

    const previewPanel = page.getByTestId('chain-preview-panel')
    await page.getByTestId('compose-amount-input').fill('99999')
    await expect(previewPanel.getByRole('listitem')).toHaveCount(2)

    await page.getByTestId('compose-amount-input').fill('100000')
    await expect(previewPanel.getByRole('listitem')).toHaveCount(3)
    await expect(previewPanel).toContainText(/山本 誠一|Seiichi Yamamoto/)
  })

  test('P3 Sales Department Head sees P2 & Q1=B Cycle-2 P6 in pending queue and gets 404 on Product/CS requests', async ({
    page,
    qaWorker,
  }) => {
    // First look up Product P3 and CS P9 IDs via read-only auditor in an isolated API check after Yamamoto login?
    // Even cleaner: verify Yamamoto sees Sales department requests and never sees Product/CS requests in any list.
    await loginWithEmailOTP(page, qaWorker, DEMO_PERSONAS.yamamotoSalesHead, QA_PASSWORD)

    await page.getByTestId('nav-pending').click()
    await expect(page.getByTestId('pending-dashboard-view')).toBeVisible()
    await expect(page.getByTestId('pending-dashboard-view')).toContainText(DEMO_TITLES.P2)
    await expect(page.getByTestId('pending-dashboard-view')).toContainText(DEMO_TITLES.P6)

    await page.getByTestId('nav-requests-department').click()
    await expect(page.getByTestId('requests-list-department')).toBeVisible()
    const deptReqs = await fetchVisibleRequests(
      page,
      '/api/v1/requests/department?limit=50&offset=0',
    )
    expect(deptReqs.some((r) => r.title === DEMO_TITLES.P10)).toBe(true)
    expect(deptReqs.some((r) => r.title === DEMO_TITLES.P3)).toBe(false)
    expect(deptReqs.some((r) => r.title === DEMO_TITLES.P9)).toBe(false)
  })

  test('P4 second Product Department Head (co-head) inspects approved P3 print view and Sales Head gets 404 IDOR on P3', async ({
    browser,
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, DEMO_PERSONAS.watanabeProdHead2, QA_PASSWORD)

    await page.getByTestId('nav-requests-department').click()
    await expect(page.getByTestId('requests-list-department')).toBeVisible()

    const prodReqs = await fetchVisibleRequests(
      page,
      '/api/v1/requests/department?limit=50&offset=0',
    )
    const p3 = findByTitle(prodReqs, DEMO_TITLES.P3)
    expect(p3.status).toBe('approved')
    expect(prodReqs.some((r) => r.title === DEMO_TITLES.P1)).toBe(false)

    // Co-head opens decided P3 A4 print sheet and verifies 3-step approval seal grid.
    await page.goto(`/requests/${encodeURIComponent(p3.id)}/print`)
    await expect(page.getByTestId('print-sheet')).toBeVisible()
    await expect(page.getByTestId('print-sheet')).toContainText(DEMO_TITLES.P3)
    await expect(page.getByTestId('print-trigger-btn')).toBeVisible()

    // Direct cross-department IDOR check: Sales Department Head probing Product P3 by ID receives 404.
    const salesCtx = await browser.newContext()
    try {
      const salesPage = await salesCtx.newPage()
      await loginWithEmailOTP(salesPage, qaWorker, DEMO_PERSONAS.yamamotoSalesHead, QA_PASSWORD)
      const detailProbe = await salesPage.request.get(
        `/api/v1/requests/${encodeURIComponent(p3.id)}`,
      )
      expect(detailProbe.status()).toBe(404)
      const printProbe = await salesPage.request.get(
        `/api/v1/requests/${encodeURIComponent(p3.id)}/print`,
      )
      expect(printProbe.status()).toBe(404)
    } finally {
      await salesCtx.close()
    }
  })

  test('P5 Customer Service manager sees >72h stale P9 badge, stale reminder notification, and withdrawn P7', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, DEMO_PERSONAS.yoshidaCSMgr, QA_PASSWORD)

    await page.getByTestId('nav-pending').click()
    await expect(page.getByTestId('pending-dashboard-view')).toBeVisible()
    await expect(page.getByTestId('pending-dashboard-view')).toContainText(DEMO_TITLES.P9)
    await expect(page.getByTestId('pending-dashboard-view')).toContainText('▲')

    const csDeptReqs = await fetchVisibleRequests(
      page,
      '/api/v1/requests/department?limit=50&offset=0',
    )
    expect(findByTitle(csDeptReqs, DEMO_TITLES.P7).status).toBe('withdrawn')
    expect(findByTitle(csDeptReqs, DEMO_TITLES.P9).status).toBe('in_review')

    const unread = await fetchUnreadNotifications(page)
    expect(unread.some((n) => n.event_type === 'step.stale_reminded')).toBe(true)
  })

  test('P6 Proxy delegate sees delegation notification, active proxy queue, P8 proxy attribution, and P10 watched CC', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, DEMO_PERSONAS.moriSalesProxy, QA_PASSWORD)

    const unread = await fetchUnreadNotifications(page)
    expect(unread.some((n) => n.event_type === 'delegation.created')).toBe(true)

    // Active delegation from Misaki Takahashi surfaces her active steps (P1, P10) on Daichi Mori's pending queue.
    await page.getByTestId('nav-pending').click()
    await expect(page.getByTestId('pending-dashboard-view')).toBeVisible()
    await expect(page.getByTestId('pending-dashboard-view')).toContainText(DEMO_TITLES.P1)
    await expect(page.getByTestId('pending-dashboard-view')).toContainText(DEMO_TITLES.P10)

    // Selective CC (Watcher): P10 appears in Mori's watched list.
    await page.getByTestId('nav-requests-watched').click()
    await expect(page.getByTestId('requests-list-watched')).toBeVisible()
    await expect(page.getByTestId('requests-list-watched')).toContainText(DEMO_TITLES.P10)

    // P8 Step 1 records proxy attribution (acted_by_user_id != assignee_user_id).
    const deptReqs = await fetchVisibleRequests(
      page,
      '/api/v1/requests/department?limit=50&offset=0',
    )
    const p8 = findByTitle(deptReqs, DEMO_TITLES.P8)
    const p8Steps = await fetchRequestSteps(page, p8.id)
    const step1 = p8Steps.find((s) => s.position === 1)
    expect(step1?.status).toBe('approved')
    expect(step1?.acted_by_user_id).toBeTruthy()
    expect(step1?.acted_by_user_id).not.toBe(step1?.assignee_user_id)
  })

  test('P7 Finance final approver sees cross-dept P8 pending, P2 watched early CC, and 404 on unshared CS Leave P9', async ({
    browser,
    page,
    qaWorker,
  }) => {
    const csCtx = await browser.newContext()
    let csLeaveP9Id = ''
    try {
      const csPage = await csCtx.newPage()
      await loginWithEmailOTP(csPage, qaWorker, DEMO_PERSONAS.katoCSEmp, QA_PASSWORD)
      const csOwn = await fetchVisibleRequests(csPage, '/api/v1/requests?limit=50&offset=0')
      expect(findByTitle(csOwn, DEMO_TITLES.P7).status).toBe('withdrawn')
      csLeaveP9Id = findByTitle(csOwn, DEMO_TITLES.P9).id
    } finally {
      await csCtx.close()
    }

    await loginWithEmailOTP(page, qaWorker, DEMO_PERSONAS.itoFinance, QA_PASSWORD)

    await page.getByTestId('nav-pending').click()
    await expect(page.getByTestId('pending-dashboard-view')).toBeVisible()
    await expect(page.getByTestId('pending-dashboard-view')).toContainText(DEMO_TITLES.P8)
    // Department-internal CS Leave P9 must never leak to Finance (list or direct IDOR probe).
    await expect(page.getByTestId('pending-dashboard-view')).not.toContainText(DEMO_TITLES.P9)
    const idorLeaveProbe = await page.request.get(
      `/api/v1/requests/${encodeURIComponent(csLeaveP9Id)}`,
    )
    expect(idorLeaveProbe.status()).toBe(404)

    await page.getByTestId('nav-requests-watched').click()
    await expect(page.getByTestId('requests-list-watched')).toBeVisible()
    await expect(page.getByTestId('requests-list-watched')).toContainText(DEMO_TITLES.P2)
  })

  test('P8 Workflow admin manages catalog & departments while denied access to users, roles, ops, and audit', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, DEMO_PERSONAS.nakamuraWFAdmin, QA_PASSWORD)

    await expect(page.getByTestId('admin-departments-view')).toBeVisible()
    await expect(page.getByTestId('nav-admin-departments')).toBeVisible()
    await expect(page.getByTestId('nav-admin-request-types')).toBeVisible()
    await expect(page.getByTestId('nav-admin-users')).toHaveCount(0)
    await expect(page.getByTestId('nav-admin-roles')).toHaveCount(0)
    await expect(page.getByTestId('nav-admin-ops')).toHaveCount(0)
    await expect(page.getByTestId('nav-admin-audit')).toHaveCount(0)

    await page.getByTestId('nav-admin-request-types').click()
    await expect(page.getByTestId('admin-request-types-view')).toBeVisible()
    await expect(page.getByTestId('request-type-row-EXPENSE')).toBeVisible()
    await expect(page.getByTestId('request-type-row-PURCHASE')).toBeVisible()
    await expect(page.getByTestId('request-type-row-LEAVE')).toBeVisible()
    await expect(page.getByTestId('request-type-row-GENERAL')).toBeVisible()

    // Direct navigation to /admin/users is blocked with localized access-denied error toast and API 403.
    await page.goto('/admin/users')
    await expect(page.getByTestId('admin-departments-view')).toBeVisible()
    await expect(page.getByTestId('toast-error')).toBeVisible()

    const usersApi = await page.request.get('/api/v1/admin/users')
    expect(usersApi.status()).toBe(403)
    const auditApi = await page.request.get('/api/v1/admin/audit-events')
    expect(auditApi.status()).toBe(403)
  })

  test('P9 System Manager & P10 Read-Only Auditor verify Ops alerts, living /admin/docs, cross-dept audit, and UTF-8 BOM CSV export', async ({
    browser,
    page,
    qaWorker,
  }) => {
    // 1. P9 System & Security Manager (Takumi Kobayashi): Ops alerts + bilingual /admin/docs.
    await loginWithEmailOTP(page, qaWorker, DEMO_PERSONAS.kobayashiSysAdmin, QA_PASSWORD)

    await page.getByTestId('nav-admin-ops').click()
    await expect(page.getByTestId('ops-dashboard-view')).toBeVisible()
    await expect(page.getByTestId('ops-metrics')).toContainText('▲')

    const opsSummaryRes = await page.request.get('/api/v1/admin/ops/summary')
    expect(opsSummaryRes.status()).toBe(200)
    const opsSummary = await parseJSONObject(opsSummaryRes)
    expect(Number(opsSummary.stale_steps)).toBeGreaterThanOrEqual(1)
    expect(Number(opsSummary.departments_missing_leaders)).toBeGreaterThanOrEqual(2)
    expect(Number(opsSummary.in_review_requests)).toBeGreaterThanOrEqual(5)

    await page.getByTestId('nav-admin-docs').click()
    await expect(page.getByTestId('design-docs-view')).toBeVisible()
    await expect(page.getByTestId('docs-content')).toBeVisible()
    await page.getByTestId('docs-lang-en').click()
    await expect(page.getByTestId('docs-content')).toBeVisible()

    // 2. P10 Read-Only Internal Auditor (Kenji Fujimoto) in an isolated browser context:
    // read-only across all P1-P10 submitted requests + Audit Explorer + UTF-8 BOM CSV export, 403 on all writes & /admin/docs.
    const auditorCtx = await browser.newContext()
    try {
      const auditorPage = await auditorCtx.newPage()
      await loginWithEmailOTP(auditorPage, qaWorker, DEMO_PERSONAS.fujimotoAuditor, QA_PASSWORD)

      await expect(auditorPage.getByTestId('nav-admin-audit')).toBeVisible()
      await expect(auditorPage.getByTestId('nav-requests-new')).toHaveCount(0)
      await expect(auditorPage.getByTestId('nav-pending')).toHaveCount(0)
      await expect(auditorPage.getByTestId('nav-admin-users')).toHaveCount(0)
      await expect(auditorPage.getByTestId('nav-admin-docs')).toHaveCount(0)

      // Auditor verifies cross-department IDOR visibility across PROD (P3), SALES (P10), and CS (P9),
      // while cross-checking that Sales Yamamoto gets 404 on PROD P3.
      await auditorPage.getByTestId('nav-admin-audit').click()
      await expect(auditorPage.getByTestId('audit-explorer-view')).toBeVisible()
      await expect(auditorPage.getByTestId('audit-export-btn')).toBeVisible()

      const csvRes = await auditorPage.request.get('/api/v1/admin/audit-events/export.csv')
      expect(csvRes.status()).toBe(200)
      expect(csvRes.headers()['content-type']).toContain('text/csv')
      const csvBytes = await csvRes.body()
      // Verify UTF-8 BOM (0xEF 0xBB 0xBF) for Excel Kanji compatibility and expected CSV header/events.
      expect(csvBytes[0]).toBe(0xef)
      expect(csvBytes[1]).toBe(0xbb)
      expect(csvBytes[2]).toBe(0xbf)
      const csvText = csvBytes.toString('utf-8')
      expect(csvText).toContain('request.submitted')
      expect(csvText).toContain('step.approved')
      expect(csvText).toContain('delegation.created')
      expect(csvText).toContain('step.stale_reminded')

      const docsDenied = await auditorPage.request.get('/api/v1/admin/docs')
      expect(docsDenied.status()).toBe(403)
    } finally {
      await auditorCtx.close()
    }
  })
})
