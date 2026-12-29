import { Marked, type Tokens } from 'marked'

export type DocSegment =
  | { readonly kind: 'html'; readonly html: string }
  | { readonly kind: 'mermaid'; readonly source: string }

const FRONT_MATTER_RE = /^---\r?\n[\s\S]*?\r?\n---\r?\n?/
const MERMAID_FENCE_RE = /^```mermaid[ \t]*\r?\n([\s\S]*?)^```[ \t]*$/gm

function escapeAttr(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/"/g, '&quot;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

function stripControlAndSpace(value: string): string {
  let out = ''
  for (let i = 0; i < value.length; i += 1) {
    if (value.charCodeAt(i) > 0x20) {
      out += value[i]
    }
  }
  return out
}

/**
 * Allows only http(s), fragment (#), root-relative (/), or relative paths without a URL scheme.
 * Blocks javascript:, vbscript:, data:, and control-character bypasses.
 */
function isSafeUrl(raw: string | null | undefined): boolean {
  if (!raw) return false
  const trimmed = raw.trim()
  if (!trimmed) return false
  const normalized = stripControlAndSpace(trimmed).toLowerCase()
  if (normalized.startsWith('http://') || normalized.startsWith('https://')) {
    return true
  }
  if (normalized.startsWith('#') || normalized.startsWith('/')) {
    return !normalized.startsWith('//')
  }
  // Relative path: must not contain a scheme before the first '/', '?', or '#'
  const beforeDelimiter = normalized.split(/[/?#]/, 1)[0] ?? ''
  return !beforeDelimiter.includes(':')
}

function createSafeMarked(): Marked {
  const instance = new Marked({ gfm: true, breaks: false, async: false })
  instance.use({
    renderer: {
      // Drop raw HTML blocks and inline HTML tags completely (defense-in-depth XSS prevention).
      html(): string {
        return ''
      },
      link(token: Tokens.Link): string {
        const inner = this.parser.parseInline(token.tokens)
        if (!isSafeUrl(token.href)) {
          return inner
        }
        const href = escapeAttr(token.href.trim())
        const titleAttr = token.title ? ` title="${escapeAttr(token.title)}"` : ''
        const isExternal = /^https?:\/\//i.test(token.href.trim())
        const targetAttr = isExternal ? ' target="_blank" rel="noopener noreferrer"' : ''
        return `<a href="${href}"${titleAttr}${targetAttr}>${inner}</a>`
      },
      image(token: Tokens.Image): string {
        if (!isSafeUrl(token.href)) {
          return escapeAttr(token.text)
        }
        const src = escapeAttr(token.href.trim())
        const alt = escapeAttr(token.text)
        const titleAttr = token.title ? ` title="${escapeAttr(token.title)}"` : ''
        return `<img src="${src}" alt="${alt}"${titleAttr} />`
      },
    },
  })
  return instance
}

const safeMarked = createSafeMarked()

/**
 * Strips leading YAML front matter (used by screen design docs) before Markdown rendering.
 */
export function stripFrontMatter(markdown: string): string {
  return markdown.replace(FRONT_MATTER_RE, '')
}

function renderSafeHtml(markdownChunk: string): string {
  const trimmed = markdownChunk.trim()
  if (!trimmed) return ''
  const result = safeMarked.parse(trimmed)
  return typeof result === 'string' ? result : ''
}

/**
 * Splits a Markdown document into safe HTML prose segments and Mermaid diagram source blocks.
 */
export function parseMarkdownDocument(rawMarkdown: string): DocSegment[] {
  const body = stripFrontMatter(rawMarkdown)
  if (!body.trim()) return []

  const segments: DocSegment[] = []
  let lastIndex = 0
  MERMAID_FENCE_RE.lastIndex = 0

  let match: RegExpExecArray | null = MERMAID_FENCE_RE.exec(body)
  while (match !== null) {
    const proseBefore = body.slice(lastIndex, match.index)
    const html = renderSafeHtml(proseBefore)
    if (html) {
      segments.push({ kind: 'html', html })
    }
    const diagramSource = (match[1] ?? '').trim()
    if (diagramSource) {
      segments.push({ kind: 'mermaid', source: diagramSource })
    }
    lastIndex = match.index + match[0].length
    match = MERMAID_FENCE_RE.exec(body)
  }

  const trailingHtml = renderSafeHtml(body.slice(lastIndex))
  if (trailingHtml) {
    segments.push({ kind: 'html', html: trailingHtml })
  }
  return segments
}
