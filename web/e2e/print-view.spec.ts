import { expect, loginWithEmailOTP, QA_ADMIN_EMAIL, QA_PASSWORD, test } from './fixtures'

test.describe('Decided request print view guard', () => {
  test('shows print unavailable guard for unknown or undecided request', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)
    await page.goto('/requests/00000000-0000-4000-8000-000000000001/print')
    await expect(page.getByTestId('request-print-view')).toBeVisible()
    await expect(page.getByTestId('print-undecided-guard')).toBeVisible()
    await expect(page.getByTestId('print-sheet')).toHaveCount(0)
  })
})
