import { expect, loginWithEmailOTP, QA_APPLICANT_EMAIL, QA_PASSWORD, test } from './fixtures'

test.describe('Unauthorized & RBAC route protection', () => {
  test('anonymous visit to /admin/users redirects to login', async ({ page }) => {
    await page.goto('/admin/users')
    await expect(page.getByTestId('login-shell')).toBeVisible()
  })

  test('non-admin sees no admin nav and is redirected away from every /admin/* route', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, QA_APPLICANT_EMAIL, QA_PASSWORD)

    await expect(page.getByTestId('account-security-view')).toBeVisible()
    await expect(page.getByTestId('nav-admin-departments')).toHaveCount(0)
    await expect(page.getByTestId('nav-admin-users')).toHaveCount(0)
    await expect(page.getByTestId('nav-admin-roles')).toHaveCount(0)

    for (const path of ['/admin/departments', '/admin/users', '/admin/roles']) {
      await page.goto(path)
      await expect(page.getByTestId('account-security-view')).toBeVisible()
    }
  })
})
