import { expect, loginWithEmailOTP, QA_ADMIN_EMAIL, QA_PASSWORD, test } from './fixtures'

test.describe('Delegation settings view', () => {
  test('renders delegation settings page from sidebar nav', async ({ page, qaWorker }) => {
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)
    await page.getByTestId('nav-delegations').click()
    await expect(page.getByTestId('delegation-settings-view')).toBeVisible()
    await expect(page.getByTestId('delegation-form')).toBeVisible()
  })
})
