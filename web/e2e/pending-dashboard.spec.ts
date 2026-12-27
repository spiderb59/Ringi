import { expect, loginWithEmailOTP, QA_APPLICANT_EMAIL, QA_PASSWORD, test } from './fixtures'

test.describe('Workflow sidebar & scoped request lists', () => {
  test('renders applicant workflow sidebar links and scoped request lists', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, QA_APPLICANT_EMAIL, QA_PASSWORD)

    await expect(page.getByTestId('nav-workflow-section')).toBeVisible()
    await expect(page.getByTestId('nav-requests-my')).toBeVisible()
    await expect(page.getByTestId('nav-requests-watched')).toBeVisible()
    await expect(page.getByTestId('nav-requests-new')).toBeVisible()

    // Non-approver must not see pending dashboard or department requests links.
    await expect(page.getByTestId('nav-pending')).toHaveCount(0)
    await expect(page.getByTestId('nav-requests-department')).toHaveCount(0)

    await page.getByTestId('nav-requests-my').click()
    await expect(page.getByTestId('requests-list-my')).toBeVisible()
    await expect(page.getByTestId('requests-search-input')).toBeVisible()
    await expect(page.getByTestId('requests-status-filter')).toBeVisible()

    await page.getByTestId('nav-requests-watched').click()
    await expect(page.getByTestId('requests-list-watched')).toBeVisible()
  })
})
