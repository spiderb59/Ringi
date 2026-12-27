import {
  expect,
  loginWithEmailOTP,
  QA_ADMIN_EMAIL,
  QA_PASSWORD,
  test,
  uniqueSuffix,
} from './fixtures'

test.describe('Admin departments & tier labels', () => {
  test('creates, edits, and deletes a department with inline confirmation', async ({
    page,
    qaWorker,
  }) => {
    const suffix = uniqueSuffix(qaWorker.workerIndex)
      .toUpperCase()
      .replace(/[^A-Z0-9-]/g, '')
    const code = `E2E-${suffix}`.slice(0, 20)

    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)
    await page.getByTestId('nav-admin-departments').click()
    await expect(page.getByTestId('admin-departments-view')).toBeVisible()
    await expect(page.getByTestId('pagination-bar')).toBeVisible()

    // Create on dedicated /admin/departments/new page.
    await page.getByTestId('dept-new-button').click()
    await expect(page.getByTestId('admin-department-edit-view')).toBeVisible()
    await page.getByTestId('dept-input-code').fill(code)
    await page.getByTestId('dept-input-name-ja').fill('E2E 検証部')
    await page.getByTestId('dept-input-name-en').fill('E2E Dept')
    await page.getByTestId('dept-submit').click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()
    await expect(page.getByTestId('admin-departments-view')).toBeVisible()

    // Search to locate the department reliably across pages.
    await page.getByTestId('depts-search-input').fill(code)
    await page.getByTestId('depts-search-form').locator('button[type="submit"]').click()
    await expect(page.getByTestId(`dept-row-${code}`)).toBeVisible()

    // Edit on dedicated /admin/departments/:id/edit page.
    await page.getByTestId(`dept-edit-${code}`).click()
    await expect(page.getByTestId('admin-department-edit-view')).toBeVisible()
    await page.getByTestId('dept-input-name-en').fill('E2E Dept Updated')
    await page.getByTestId('dept-submit').click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()
    await page.getByTestId('depts-search-input').fill(code)
    await page.getByTestId('depts-search-form').locator('button[type="submit"]').click()
    await expect(page.getByTestId(`dept-row-${code}`)).toContainText('E2E Dept Updated')

    // Delete via ConfirmDialog modal.
    await page.getByTestId(`dept-delete-${code}`).click()
    await expect(page.getByTestId('confirm-dialog')).toBeVisible()
    await page.getByTestId(`dept-confirm-delete-${code}`).click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()
    await expect(page.getByTestId(`dept-row-${code}`)).toHaveCount(0)
  })

  test('overrides manager tier label, persists across reload, and restores default', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)
    await page.getByTestId('nav-admin-departments').click()
    await page.getByTestId('tier-labels-button').click()
    await expect(page.getByTestId('admin-tier-labels-view')).toBeVisible()
    await expect(page.getByTestId('tier-labels-form')).toBeVisible()

    try {
      await page.getByTestId('tier-input-manager-ja').fill('チーム長')
      await page.getByTestId('tier-input-manager-en').fill('Team Lead')
      await page.getByTestId('tier-labels-submit').click()
      await expect(page.getByTestId('tier-labels-notice')).toBeVisible()
      await expect(page.getByTestId('tier-overridden-manager')).toBeVisible()

      await page.reload()
      await expect(page.getByTestId('tier-labels-form')).toBeVisible()
      await expect(page.getByTestId('tier-overridden-manager')).toBeVisible()
      await expect(page.getByTestId('tier-input-manager-en')).toHaveValue('Team Lead')
    } finally {
      // Always restore defaults so global QA state is never left mutated.
      const resetBtn = page.getByTestId('tier-reset-manager')
      if (await resetBtn.isVisible().catch(() => false)) {
        await resetBtn.click()
        const submitBtn = page.getByTestId('tier-labels-submit')
        if (await submitBtn.isEnabled().catch(() => false)) {
          await submitBtn.click()
          await expect(page.getByTestId('tier-labels-notice')).toBeVisible()
        }
      }
    }

    await expect(page.getByTestId('tier-overridden-manager')).toHaveCount(0)
  })
})
