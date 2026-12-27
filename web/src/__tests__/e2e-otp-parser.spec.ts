import { describe, expect, it } from 'vitest'
import { extractOTP, extractOTPFromText } from '../../e2e/otp-parser'

describe('E2E Mailpit OTP parser', () => {
  it('reproduces P4 failure mode: truncated Japanese Mailpit snippet contains no code', () => {
    const truncatedJaSnippet =
      'Ringi のログイン確認コード（有効期限 5 分）です。 Ringi DEVELOPMENT 山田 太郎 様 Ringi へのログイン確認コードをお送りします。以下の 6 桁のコードを...'
    expect(extractOTPFromText(truncatedJaSnippet)).toBeNull()
  })

  it('extracts code from full P4 Japanese plain-text body', () => {
    const jaText = [
      'Ringi [DEVELOPMENT]',
      '========================================',
      '',
      '山田 太郎 様',
      '',
      'Ringi へのログイン確認コードをお送りします。',
      '以下の 6 桁のコードを入力してサインインを完了してください。',
      '',
      '確認コード: 482910',
      '',
      '有効期限: 5 分間（10:19 JST まで）',
    ].join('\r\n')
    expect(extractOTP(jaText, undefined, undefined)).toBe('482910')
  })

  it('extracts code from full P4 English plain-text body', () => {
    const enText = [
      'Ringi [QA]',
      '========================================',
      'Hello QA Applicant,',
      'Verification code: 913572',
      'Valid for 5 minutes (until 10:19 JST).',
    ].join('\r\n')
    expect(extractOTP(enText, undefined, undefined)).toBe('913572')
  })

  it('falls back to HTML body while ignoring style blocks and hex colors', () => {
    const hex = '#' + '123456'
    const html = `<html><head><style>.x { color: ${hex}; }</style></head><body><span>654321</span></body></html>`
    expect(extractOTP(undefined, html, undefined)).toBe('654321')
  })

  it('falls back to legacy snippet format when full body is absent', () => {
    const legacySnippet =
      'Ringi ログイン確認コード (Verification Code): 977696 有効期限 (Expires at): 2026-12-22T14:32:42Z'
    expect(extractOTP(undefined, undefined, legacySnippet)).toBe('977696')
  })
})
