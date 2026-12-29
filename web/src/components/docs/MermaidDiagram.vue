<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  source: string
}>()

const { t } = useI18n()

const svgDataUrl = ref<string | null>(null)
const renderFailed = ref(false)
let renderSeq = 0
let unmounted = false

let mermaidInitialized = false

function ensureSvgXmlns(svg: string): string {
  if (/xmlns=/.test(svg)) return svg
  return svg.replace('<svg', '<svg xmlns="http://www.w3.org/2000/svg"')
}

async function renderDiagram(source: string): Promise<void> {
  const currentSeq = ++renderSeq
  svgDataUrl.value = null
  renderFailed.value = false

  const trimmed = source.trim()
  if (!trimmed) {
    renderFailed.value = true
    return
  }

  try {
    const { default: mermaid } = await import('mermaid')
    if (!mermaidInitialized) {
      mermaid.initialize({
        startOnLoad: false,
        securityLevel: 'strict',
        theme: 'neutral',
      })
      mermaidInitialized = true
    }

    const id = `ringi-mermaid-${currentSeq}-${Math.random().toString(36).slice(2, 8)}`
    const { svg } = await mermaid.render(id, trimmed)
    if (unmounted || currentSeq !== renderSeq) return
    const normalizedSvg = ensureSvgXmlns(svg)
    svgDataUrl.value = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(normalizedSvg)}`
  } catch {
    if (unmounted || currentSeq !== renderSeq) return
    renderFailed.value = true
  }
}

watch(
  () => props.source,
  (next) => {
    void renderDiagram(next)
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  unmounted = true
})
</script>

<template>
  <figure class="mermaid-figure">
    <img
      v-if="svgDataUrl"
      :src="svgDataUrl"
      :alt="t('docsViewer.diagramAlt')"
      class="mermaid-img"
      data-testid="mermaid-diagram"
    />
    <pre
      v-else-if="renderFailed"
      class="mermaid-fallback"
      data-testid="mermaid-fallback"
    ><code>{{ source }}</code></pre>
    <p v-else class="mermaid-loading" aria-busy="true">{{ t('workflow.loading') }}</p>
  </figure>
</template>

<style scoped>
.mermaid-figure {
  margin: var(--space-4) 0;
  padding: var(--space-4);
  background: var(--color-bg-canvas);
  border: var(--table-border-line);
  border-radius: var(--radius-sm);
  overflow-x: auto;
}

.mermaid-img {
  display: block;
  max-width: 100%;
  height: auto;
  margin: 0 auto;
}

.mermaid-fallback {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  color: var(--color-text-primary);
}

.mermaid-loading {
  margin: 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
</style>
