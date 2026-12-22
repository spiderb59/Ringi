import {
  expect,
  loginWithEmailOTP,
  QA_ADMIN_EMAIL,
  QA_PASSWORD,
  test,
  uniqueSuffix,
} from './fixtures'

test.describe('Admin users management', () => {
  test('provisions, edits, confirms revoke/reset, and deactivates a user', async ({
    page,
    qaWorker,
  }) => {
    const suffix = uniqueSuffix(qaWorker.workerIndex)
    const email = `e2e-user-${suffix}@qa.local`
    const password = 'RingiUser-E2E-2026!'

    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)
    await page.getByTestId('nav-admin-users').click()
    await expect(page.getByTestId('admin-users-view')).toBeVisible()
    await expect(page.getByTestId('pagination-bar')).toBeVisible()

    // Create user on dedicated /admin/users/new page.
    await page.getByTestId('user-new-button').click()
    await expect(page.getByTestId('admin-user-edit-view')).toBeVisible()
    await page.getByTestId('user-input-email').fill(email)
    await page.getByTestId('user-input-password').fill(password)
    await page.getByTestId('user-input-name-ja').fill('E2E ユーザー')
    await page.getByTestId('user-input-name-en').fill('E2E User')
    await page.getByTestId('user-role-checkbox-applicant').check()
    await page.getByTestId('user-submit').click()
    await expect(page.getByTestId('toast-success')).toBeVisible()
    await expect(page.getByTestId('admin-users-view')).toBeVisible()

    // Filter to find the newly created user cleanly regardless of page order.
    await page.getByTestId('users-filter-search').fill(email)
    await page.getByTestId('users-filter-form').locator('button[type="submit"]').click()
    await expect(page.getByTestId(`user-row-${email}`)).toBeVisible()

    // Edit user on dedicated /admin/users/:id/edit page.
    await page.getByTestId(`user-edit-${email}`).click()
    await expect(page.getByTestId('admin-user-edit-view')).toBeVisible()
    await page.getByTestId('user-input-name-ja').fill('E2E ユーザー更新')
    await page.getByTestId('user-input-name-en').fill('E2E User Updated')
    await page.getByTestId('user-submit').click()
    await expect(page.getByTestId('toast-success')).toBeVisible()
    await page.getByTestId('users-filter-search').fill(email)
    await page.getByTestId('users-filter-form').locator('button[type="submit"]').click()
    await expect(page.getByTestId(`user-row-${email}`)).toContainText('E2E ユーザー更新')

    // Revoke sessions: cancel first, then confirm in modal via overflow menu.
    await page.getByTestId(`user-actions-${email}`).click()
    await page.getByTestId(`user-revoke-sessions-${email}`).click()
    await expect(page.getByTestId('confirm-dialog')).toBeVisible()
    await page.getByTestId(`user-cancel-revoke-sessions-${email}`).click()
    await expect(page.getByTestId('confirm-dialog')).toHaveCount(0)

    await page.getByTestId(`user-actions-${email}`).click()
    await page.getByTestId(`user-revoke-sessions-${email}`).click()
    await page.getByTestId(`user-confirm-revoke-sessions-${email}`).click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()

    // Reset passkeys: cancel first, then confirm in modal via overflow menu.
    await page.getByTestId(`user-actions-${email}`).click()
    await page.getByTestId(`user-reset-passkeys-${email}`).click()
    await expect(page.getByTestId('confirm-dialog')).toBeVisible()
    await page.getByTestId(`user-cancel-reset-passkeys-${email}`).click()
    await expect(page.getByTestId('confirm-dialog')).toHaveCount(0)

    await page.getByTestId(`user-actions-${email}`).click()
    await page.getByTestId(`user-reset-passkeys-${email}`).click()
    await page.getByTestId(`user-confirm-reset-passkeys-${email}`).click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()

    // Deactivate with modal confirm via overflow menu.
    await page.getByTestId(`user-actions-${email}`).click()
    await page.getByTestId(`user-deactivate-${email}`).click()
    await expect(page.getByTestId('confirm-dialog')).toBeVisible()
    await page.getByTestId(`user-confirm-deactivate-${email}`).click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()
    await expect(page.getByTestId(`user-row-${email}`)).toContainText('無効')
  })
})
