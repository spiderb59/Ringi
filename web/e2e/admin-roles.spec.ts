import {
  expect,
  loginWithEmailOTP,
  QA_ADMIN_EMAIL,
  QA_PASSWORD,
  test,
  uniqueSuffix,
} from './fixtures'

test.describe('Admin RBAC roles management', () => {
  test('creates, edits, and deletes a custom role with inline confirmation', async ({
    page,
    qaWorker,
  }) => {
    const suffix = uniqueSuffix(qaWorker.workerIndex).replace(/[^a-z0-9]/g, '')
    const code = `e2e_role_${suffix}`.slice(0, 30)

    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)
    await page.getByTestId('nav-admin-roles').click()
    await expect(page.getByTestId('admin-roles-view')).toBeVisible()
    await expect(page.getByTestId('pagination-bar')).toBeVisible()

    // Create on dedicated /admin/roles/new page using grouped permission matrix.
    await page.getByTestId('role-new-button').click()
    await expect(page.getByTestId('admin-role-edit-view')).toBeVisible()
    await expect(page.getByTestId('role-permission-matrix')).toBeVisible()
    await page.getByTestId('role-input-code').fill(code)
    await page.getByTestId('role-input-name-ja').fill('E2E ロール')
    await page.getByTestId('role-input-name-en').fill('E2E Role')
    await page.getByTestId('role-perm-audit:read').check()
    await page.getByTestId('role-submit').click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()
    await expect(page.getByTestId('admin-roles-view')).toBeVisible()

    // Search to locate the custom role reliably.
    await page.getByTestId('roles-search-input').fill(code)
    await page.getByTestId('roles-search-form').locator('button[type="submit"]').click()
    await expect(page.getByTestId(`role-row-${code}`)).toBeVisible()

    // Edit on dedicated /admin/roles/:id/edit page.
    await page.getByTestId(`role-edit-${code}`).click()
    await expect(page.getByTestId('admin-role-edit-view')).toBeVisible()
    await page.getByTestId('role-input-name-ja').fill('E2E ロール更新')
    await page.getByTestId('role-input-name-en').fill('E2E Role Updated')
    await page.getByTestId('role-submit').click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()
    await page.getByTestId('roles-search-input').fill(code)
    await page.getByTestId('roles-search-form').locator('button[type="submit"]').click()
    await expect(page.getByTestId(`role-row-${code}`)).toContainText('E2E ロール更新')

    // Delete via ConfirmDialog modal.
    await page.getByTestId(`role-delete-${code}`).click()
    await expect(page.getByTestId('confirm-dialog')).toBeVisible()
    await page.getByTestId(`role-confirm-delete-${code}`).click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()
    await expect(page.getByTestId(`role-row-${code}`)).toHaveCount(0)
  })
})
