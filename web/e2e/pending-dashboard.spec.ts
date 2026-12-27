import { expect, loginWithEmailOTP, QA_ADMIN_EMAIL, QA_PASSWORD, test } from './fixtures'

test.describe('Pending approvals dashboard & navigation', () => {
  test('renders workflow sidebar links and pending dashboard view', async ({ page, qaWorker }) => {
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)

    await expect(page.getByTestId('nav-workflow-section')).toBeVisible()
    await expect(page.getByTestId('nav-pending')).toBeVisible()
    await expect(page.getByTestId('nav-requests-my')).toBeVisible()
    await expect(page.getByTestId('nav-requests-watched')).toBeVisible()
    await expect(page.getByTestId('nav-requests-department')).toBeVisible()
    await expect(page.getByTestId('nav-requests-new')).toBeVisible()

    await page.getByTestId('nav-pending').click()
    await expect(page.getByTestId('pending-dashboard-view')).toBeVisible()
  })

  test('renders scoped request lists with search controls', async ({ page, qaWorker }) => {
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)

    await page.getByTestId('nav-requests-my').click()
    await expect(page.getByTestId('requests-list-my')).toBeVisible()
    await expect(page.getByTestId('requests-search-input')).toBeVisible()
    await expect(page.getByTestId('requests-status-filter')).toBeVisible()

    await page.getByTestId('nav-requests-watched').click()
    await expect(page.getByTestId('requests-list-watched')).toBeVisible()

    await page.getByTestId('nav-requests-department').click()
    await expect(page.getByTestId('requests-list-department')).toBeVisible()
  })
})
