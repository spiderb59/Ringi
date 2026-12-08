import { expect, test } from './fixtures'

test.describe('QA Foundation Smoke', () => {
  test('boots on QA, renders login shell, and displays backend-driven vermillion QA banner', async ({
    page,
    request,
    qaWorker,
  }) => {
    expect(qaWorker.email).toMatch(/^worker\d+@qa\.local$/)

    // 1. Verify /api/v1/meta reports environment === "qa" and /api/openapi.yaml is served.
    const metaRes = await request.get('/api/v1/meta')
    expect(metaRes.ok()).toBe(true)
    const metaJson = (await metaRes.json()) as { product_name: string; environment: string }
    expect(metaJson.product_name).toBe('Ringi')
    expect(metaJson.environment).toBe('qa')

    const specRes = await request.get('/api/openapi.yaml')
    expect(specRes.ok()).toBe(true)
    expect(await specRes.text()).toContain('openapi: 3.1.0')

    // 2. Navigate to root SPA and verify login shell + backend-driven QA banner + "(QA)" title suffix.
    await page.goto('/')

    await expect(page.getByTestId('login-shell')).toBeVisible()

    const banner = page.getByTestId('qa-banner')
    await expect(banner).toBeVisible()
    await expect(banner).toContainText('QA ENVIRONMENT')

    const bgColor = await banner.evaluate((el) => getComputedStyle(el).backgroundColor)
    // Vermillion #D9481C === rgb(217, 72, 28)
    expect(bgColor).toBe('rgb(217, 72, 28)')

    await expect(page).toHaveTitle(/\(QA\)$/)
  })
})
