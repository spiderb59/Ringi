import fs from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import { parseMarkdownDocument } from '../utils/markdown'

function collectMarkdownFiles(dir: string): string[] {
  const results: string[] = []
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      results.push(...collectMarkdownFiles(full))
    } else if (entry.isFile() && entry.name.endsWith('.md')) {
      results.push(full)
    }
  }
  return results.sort()
}

describe('Markdown and Mermaid diagram docs validation', () => {
  it('splits prose and mermaid blocks cleanly without leaking raw fences', () => {
    const sample = [
      '---',
      'screen_id: SAMPLE-01',
      '---',
      '# Title',
      '',
      '```mermaid',
      'flowchart LR',
      '  A["Start"] -->|"ok"| B["End"]',
      '```',
      '',
      'Trailing paragraph.',
    ].join('\n')

    const segments = parseMarkdownDocument(sample)
    expect(segments).toHaveLength(3)
    expect(segments[0]?.kind).toBe('html')
    expect(segments[1]).toEqual({
      kind: 'mermaid',
      source: 'flowchart LR\n  A["Start"] -->|"ok"| B["End"]',
    })
    expect(segments[2]?.kind).toBe('html')
  })

  it('has valid Mermaid syntax across README.md, README.ja.md, and all docs/{en,jp} files', async () => {
    const repoRoot = path.resolve(process.cwd(), '..')
    const mdFiles = [
      path.join(repoRoot, 'README.md'),
      path.join(repoRoot, 'README.ja.md'),
      ...collectMarkdownFiles(path.join(repoRoot, 'docs', 'en')),
      ...collectMarkdownFiles(path.join(repoRoot, 'docs', 'jp')),
    ]

    const { default: mermaid } = await import('mermaid')
    mermaid.initialize({ startOnLoad: false, securityLevel: 'strict' })

    let diagramCount = 0
    for (const file of mdFiles) {
      const raw = fs.readFileSync(file, 'utf-8')
      const segments = parseMarkdownDocument(raw)
      for (const seg of segments) {
        if (seg.kind !== 'mermaid') continue
        diagramCount += 1
        const rel = path.relative(repoRoot, file)
        await expect(
          mermaid.parse(seg.source),
          `Invalid Mermaid syntax in ${rel}`,
        ).resolves.toBeTruthy()
      }
    }
    expect(diagramCount).toBeGreaterThanOrEqual(12)
  })
})
