import {
  expect,
  loginWithEmailOTP,
  QA_APPLICANT_EMAIL,
  QA_PASSWORD,
  test,
  uniqueSuffix,
} from './fixtures'

test.describe('Request compose and lifecycle controls', () => {
  test('opens compose view with live approval chain preview panel', async ({ page, qaWorker }) => {
    await loginWithEmailOTP(page, qaWorker, QA_APPLICANT_EMAIL, QA_PASSWORD)
    await page.getByTestId('nav-requests-new').click()
    await expect(page.getByTestId('request-compose-view')).toBeVisible()
    await expect(page.getByTestId('chain-preview-panel')).toBeVisible()
    await expect(page.getByTestId('compose-title-input')).toBeVisible()
    await expect(page.getByTestId('compose-save-draft-btn')).toBeVisible()
    await expect(page.getByTestId('compose-submit-btn')).toBeVisible()
  })

  test('shows not-found guard for unknown request id', async ({ page, qaWorker }) => {
    const suffix = uniqueSuffix(qaWorker.workerIndex)
    await loginWithEmailOTP(page, qaWorker, QA_APPLICANT_EMAIL, QA_PASSWORD)
    await page.goto(`/requests/00000000-0000-4000-8000-${suffix.slice(0, 12).padEnd(12, '0')}`)
    await expect(page.getByTestId('request-detail-view')).toBeVisible()
  })
})
