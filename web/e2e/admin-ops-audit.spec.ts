import { expect, loginWithEmailOTP, QA_ADMIN_EMAIL, QA_PASSWORD, test } from './fixtures'

test.describe('Admin ops dashboard, audit explorer, and docs viewer', () => {
  test('navigates ops dashboard, audit explorer, and embedded docs viewer', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)

    await page.getByTestId('nav-admin-ops').click()
    await expect(page.getByTestId('ops-dashboard-view')).toBeVisible()
    await expect(page.getByTestId('ops-metrics')).toBeVisible()

    await page.getByTestId('nav-admin-audit').click()
    await expect(page.getByTestId('audit-explorer-view')).toBeVisible()
    await expect(page.getByTestId('audit-export-btn')).toBeVisible()

    await page.getByTestId('nav-admin-docs').click()
    await expect(page.getByTestId('design-docs-view')).toBeVisible()
    await page.getByTestId('docs-lang-en').click()
    await expect(page.getByTestId('docs-content')).toBeVisible()

    // Open architecture doc containing Mermaid diagrams and verify Markdown + SVG diagram render under strict CSP.
    await page.getByRole('button', { name: 'architecture/system-architecture.md' }).click()
    await expect(page.getByTestId('docs-content').locator('h1')).toBeVisible()
    const firstDiagram = page.getByTestId('mermaid-diagram').first()
    await expect(firstDiagram).toBeVisible()
    const naturalWidth = await firstDiagram.evaluate((el: HTMLImageElement) => el.naturalWidth)
    expect(naturalWidth).toBeGreaterThan(0)
  })
})
