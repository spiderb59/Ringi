import {
  expect,
  loginWithEmailOTP,
  QA_ADMIN_EMAIL,
  QA_PASSWORD,
  test,
  uniqueSuffix,
} from './fixtures'

test.describe('Authentication & mandatory 2FA', () => {
  test('admin signs in via email OTP and sees QA banner and admin nav', async ({
    page,
    qaWorker,
  }) => {
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)

    await expect(page.getByTestId('admin-departments-view')).toBeVisible()
    await expect(page.getByTestId('qa-banner')).toBeVisible()
    await expect(page.getByTestId('nav-admin-departments')).toBeVisible()
    await expect(page.getByTestId('nav-admin-users')).toBeVisible()
    await expect(page.getByTestId('nav-admin-roles')).toBeVisible()
  })

  test('wrong OTP is rejected and a subsequent valid OTP succeeds', async ({
    page,
    qaWorker,
  }) => {
    // Provision a dedicated user for this test so concurrent logins never collide on its OTP mailbox.
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)
    const suffix = uniqueSuffix(qaWorker.workerIndex)
    const testEmail = `otp-${suffix}@qa.local`
    const testPass = 'RingiOTP-Test-2026!'

    await page.getByTestId('nav-admin-users').click()
    await expect(page.getByTestId('admin-users-view')).toBeVisible()
    await page.getByTestId('user-new-button').click()
    await expect(page.getByTestId('admin-user-edit-view')).toBeVisible()
    await page.getByTestId('user-input-email').fill(testEmail)
    await page.getByTestId('user-input-password').fill(testPass)
    await page.getByTestId('user-input-name-ja').fill('OTP 検証')
    await page.getByTestId('user-input-name-en').fill('OTP Tester')
    await page.getByTestId('user-role-checkbox-applicant').check()
    await page.getByTestId('user-submit').click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()
    await expect(page.getByTestId('admin-users-view')).toBeVisible()

    await page.getByTestId('signout-button').click()
    await expect(page.getByTestId('login-shell')).toBeVisible()

    const beforeIDs = await qaWorker.snapshotMessageIDs(testEmail)
    await page.locator('#login-email').fill(testEmail)
    await page.locator('#login-password').fill(testPass)
    await page.getByTestId('login-submit').click()
    await expect(page.getByTestId('two-factor-view')).toBeVisible()

    const validOTP = await qaWorker.waitForOTP(testEmail, 10_000, beforeIDs)
    const wrongOTP = validOTP === '000000' ? '111111' : '000000'

    await page.getByTestId('otp-input').fill(wrongOTP)
    await page.getByTestId('verify-otp-submit').click()
    await expect(page.getByTestId('two-factor-error')).toBeVisible()

    await page.getByTestId('otp-input').fill(validOTP)
    await page.getByTestId('verify-otp-submit').click()
    await expect(page.getByTestId('account-security-view')).toBeVisible()
  })

  test('registers and signs in with a passkey via Chromium virtual authenticator', async ({
    page,
    context,
    qaWorker,
  }) => {
    const cdp = await context.newCDPSession(page)
    await cdp.send('WebAuthn.enable')
    await cdp.send('WebAuthn.addVirtualAuthenticator', {
      options: {
        protocol: 'ctap2',
        transport: 'internal',
        hasResidentKey: true,
        hasUserVerification: true,
        isUserVerified: true,
        automaticPresenceSimulation: true,
      },
    })

    // Create a dedicated user so passkey enrollment never mutates seeded accounts.
    await loginWithEmailOTP(page, qaWorker, QA_ADMIN_EMAIL, QA_PASSWORD)
    const suffix = uniqueSuffix(qaWorker.workerIndex)
    const pkEmail = `pk-${suffix}@qa.local`
    const pkPass = 'RingiPK-Test-2026!'

    await page.getByTestId('nav-admin-users').click()
    await expect(page.getByTestId('admin-users-view')).toBeVisible()
    await page.getByTestId('user-new-button').click()
    await expect(page.getByTestId('admin-user-edit-view')).toBeVisible()
    await page.getByTestId('user-input-email').fill(pkEmail)
    await page.getByTestId('user-input-password').fill(pkPass)
    await page.getByTestId('user-input-name-ja').fill('パスキー 検証')
    await page.getByTestId('user-input-name-en').fill('Passkey Tester')
    await page.getByTestId('user-role-checkbox-applicant').check()
    await page.getByTestId('user-submit').click()
    await expect(page.getByTestId('toast-success').last()).toBeVisible()
    await expect(page.getByTestId('admin-users-view')).toBeVisible()

    await page.getByTestId('signout-button').click()
    await loginWithEmailOTP(page, qaWorker, pkEmail, pkPass)

    await page.getByTestId('new-passkey-label').fill(`QA Virtual Key ${suffix}`)
    await page.getByTestId('register-passkey-button').click()
    await expect(page.getByTestId('passkey-notice')).toBeVisible()
    await expect(page.getByTestId('passkey-list')).toContainText(`QA Virtual Key ${suffix}`)

    await page.getByTestId('signout-button').click()
    await expect(page.getByTestId('login-shell')).toBeVisible()

    await page.locator('#login-email').fill(pkEmail)
    await page.locator('#login-password').fill(pkPass)
    await page.getByTestId('login-submit').click()
    await expect(page.getByTestId('two-factor-view')).toBeVisible()

    await page.getByTestId('mode-passkey').click()
    await expect(page.getByTestId('passkey-login-panel')).toBeVisible()
    await page.getByTestId('passkey-verify-button').click()
    await expect(page.getByTestId('account-security-view')).toBeVisible()
  })
})
