import { expect, loginWithEmailOTP, QA_ADMIN_EMAIL, QA_PASSWORD, test } from './fixtures'

test.describe('Locale persistence, keyboard modal navigation, and responsive layout', () => {
  test('toggles JA/EN live and persists across reload without breaking html lang', async ({
    page,
  }) => {
    await page.goto('/login')
    await expect(page.getByTestId('login-shell')).toBeVisible()

    const initialLang = await page.evaluate(() => document.documentElement.lang)
    const nextLang = initialLang === 'ja' ? 'en' : 'ja'

    await page.getByTestId('locale-toggle').click()
    await expect(page.locator('html')).toHaveAttribute('lang', nextLang)
    await expect(page.getByTestId('login-shell')).toContainText(
      nextLang === 'en' ? 'Sign In' : 'サインイン',
    )

    await page.reload()
    await expect(page.locator('html')).toHaveAttribute('lang', nextLang)
    await expect(page.getByTestId('login-shell')).toContainText(
      nextLang === 'en' ? 'Sign In' : 'サインイン',
    )

    // Restore original locale so subsequent tests start cleanly.
    await page.getByTestId('locale-toggle').click()
    await expect(page.locator('html')).toHaveAttribute('lang', initialLang)
  })

  test('verifies keyboard modal Escape/focus return and mobile/desktop responsive shell', async ({
    page,
    qaWorker,
  }) => {
    await page.setViewportSize({ width: 1280, height: 800 })
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)

    // Desktop: persistent sidebar visible, mobile toggle hidden.
    await expect(page.getByTestId('app-sidebar')).toBeVisible()
    await expect(page.getByTestId('nav-toggle')).not.toBeVisible()

    // Keyboard modal check on Departments page (open delete confirm, Escape closes & restores focus).
    await page.getByTestId('nav-admin-departments').click()
    await expect(page.getByTestId('admin-departments-view')).toBeVisible()
    const firstDeleteBtn = page.locator('[data-testid^="dept-delete-"]').first()
    await expect(firstDeleteBtn).toBeVisible()
    await firstDeleteBtn.focus()
    await firstDeleteBtn.click()
    await expect(page.getByTestId('confirm-dialog')).toBeVisible()

    await page.keyboard.press('Escape')
    await expect(page.getByTestId('confirm-dialog')).toHaveCount(0)
    await expect(firstDeleteBtn).toBeFocused()

    // Mobile (375x812): sidebar collapses behind nav-toggle, Escape closes drawer & returns focus, no horizontal overflow.
    await page.setViewportSize({ width: 375, height: 812 })
    const navToggle = page.getByTestId('nav-toggle')
    await expect(navToggle).toBeVisible()
    await expect(navToggle).toHaveAttribute('aria-expanded', 'false')
    await expect(page.getByTestId('app-sidebar')).not.toBeVisible()

    const hasHorizontalOverflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    )
    expect(hasHorizontalOverflow).toBe(false)

    await navToggle.click()
    await expect(navToggle).toHaveAttribute('aria-expanded', 'true')
    await expect(page.getByTestId('app-sidebar')).toBeVisible()

    await page.keyboard.press('Escape')
    await expect(navToggle).toHaveAttribute('aria-expanded', 'false')
    await expect(page.getByTestId('app-sidebar')).not.toBeVisible()
    await expect(navToggle).toBeFocused()
  })
})
