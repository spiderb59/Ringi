import fs from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import en from '../i18n/en.json'
import ja from '../i18n/ja.json'

function flattenEntries(obj: Record<string, unknown>, prefix = ''): Map<string, unknown> {
  const out = new Map<string, unknown>()
  for (const [key, value] of Object.entries(obj)) {
    const nextPath = prefix ? `${prefix}.${key}` : key
    if (value !== null && typeof value === 'object' && !Array.isArray(value)) {
      for (const [childKey, childVal] of flattenEntries(
        value as Record<string, unknown>,
        nextPath,
      )) {
        out.set(childKey, childVal)
      }
    } else {
      out.set(nextPath, value)
    }
  }
  return out
}

function extractPlaceholders(template: string): string[] {
  // Ignore vue-i18n literal escapes such as {'@'} and collect named {placeholder} tokens.
  const withoutLiterals = template.replace(/\{'[^']*'\}/g, '')
  const matches = withoutLiterals.matchAll(/\{([a-zA-Z0-9_]+)\}/g)
  return Array.from(new Set(Array.from(matches, (m) => m[1] ?? ''))).sort()
}

function collectProductionSourceFiles(dir: string): string[] {
  const results: string[] = []
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const fullPath = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      if (entry.name === '__tests__') continue
      results.push(...collectProductionSourceFiles(fullPath))
    } else if (
      entry.isFile() &&
      (entry.name.endsWith('.vue') || entry.name.endsWith('.ts')) &&
      entry.name !== 'schema.d.ts'
    ) {
      results.push(fullPath)
    }
  }
  return results
}

describe('U8-C2 JA/EN copy, placeholder, and call-site parity', () => {
  const jaMap = flattenEntries(ja)
  const enMap = flattenEntries(en)

  it('maintains 100% identical key paths with zero missing or orphan keys', () => {
    const jaKeys = Array.from(jaMap.keys()).sort()
    const enKeys = Array.from(enMap.keys()).sort()
    expect(jaKeys).toEqual(enKeys)
    expect(jaKeys.length).toBeGreaterThan(0)
  })

  it('ensures every leaf value is a non-empty string without raw ASCII triple-dot ellipses', () => {
    for (const [key, jaVal] of jaMap.entries()) {
      const enVal = enMap.get(key)
      expect(typeof jaVal, `ja.${key} must be a string`).toBe('string')
      expect(typeof enVal, `en.${key} must be a string`).toBe('string')
      expect((jaVal as string).trim().length, `ja.${key} must not be blank`).toBeGreaterThan(0)
      expect((enVal as string).trim().length, `en.${key} must not be blank`).toBeGreaterThan(0)
      expect(jaVal as string, `ja.${key} should use typographic …`).not.toContain('...')
      expect(enVal as string, `en.${key} should use typographic …`).not.toContain('...')
    }
  })

  it('enforces exact {placeholder} interpolation token parity across every JA/EN key', () => {
    const mismatches: string[] = []
    for (const [key, jaVal] of jaMap.entries()) {
      const enVal = enMap.get(key)
      if (typeof jaVal !== 'string' || typeof enVal !== 'string') continue
      const jaVars = extractPlaceholders(jaVal)
      const enVars = extractPlaceholders(enVal)
      if (jaVars.join(',') !== enVars.join(',')) {
        mismatches.push(`${key}: ja=[${jaVars.join(',')}] vs en=[${enVars.join(',')}]`)
      }
    }
    expect(mismatches).toEqual([])
  })

  it('enforces consistent Japanese corporate terminology (部署 over drifted 部門)', () => {
    const driftedKeys: string[] = []
    for (const [key, jaVal] of jaMap.entries()) {
      if (typeof jaVal === 'string' && jaVal.includes('部門')) {
        driftedKeys.push(`${key}: ${jaVal}`)
      }
    }
    expect(driftedKeys).toEqual([])
  })

  it('verifies every static t("...") key in production source resolves in both locales', () => {
    const srcRoot = path.resolve(__dirname, '..')
    const files = collectProductionSourceFiles(srcRoot)
    const missing: string[] = []
    const callRegex = /\bt\(\s*['"]([a-zA-Z0-9_.]+)['"]/g

    for (const file of files) {
      const content = fs.readFileSync(file, 'utf-8')
      for (const match of content.matchAll(callRegex)) {
        const key = match[1]
        if (!key) continue
        if (!jaMap.has(key) || !enMap.has(key)) {
          missing.push(`${path.relative(srcRoot, file)} -> ${key}`)
        }
      }
    }
    expect(missing).toEqual([])
  })
})
