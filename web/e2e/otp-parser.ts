export function extractOTPFromText(text: string | undefined): string | null {
  if (!text) return null
  const labeled = text.match(/(?:確認コード|verification\s+code)\s*[:：]\s*(\d{6})\b/i)
  if (labeled) return labeled[1]
  const generic = text.match(/\b(\d{6})\b/)
  return generic ? generic[1] : null
}

export function extractOTPFromHTML(html: string | undefined): string | null {
  if (!html) return null
  const stripped = html
    .replace(/<style[\s\S]*?<\/style>/gi, ' ')
    .replace(/<[^>]+>/g, ' ')
  return extractOTPFromText(stripped)
}

export function extractOTP(
  text: string | undefined,
  html: string | undefined,
  snippet: string | undefined,
): string | null {
  return extractOTPFromText(text) ?? extractOTPFromHTML(html) ?? extractOTPFromText(snippet)
}
