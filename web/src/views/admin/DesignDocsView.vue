<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getActiveApiClient, type DocListItem } from '../../api/client'
import { useToast } from '../../composables/useToast'
import { localizeApiError } from '../../i18n/errors'

const { t, locale } = useI18n()
const toast = useToast()

const docLang = ref<'en' | 'jp'>(locale.value === 'en' ? 'en' : 'jp')
const docs = ref<DocListItem[]>([])
const selectedPath = ref('')
const content = ref('')
const loading = ref(false)

async function loadList(): Promise<void> {
  loading.value = true
  try {
    const res = await getActiveApiClient().listAdminDocs(docLang.value)
    docs.value = res.docs
    if (res.docs.length > 0) {
      await openDoc(res.docs[0].path)
    } else {
      selectedPath.value = ''
      content.value = ''
    }
  } catch (err) {
    toast.showError(localizeApiError(err, t).banner)
  } finally {
    loading.value = false
  }
}

async function openDoc(path: string): Promise<void> {
  selectedPath.value = path
  try {
    const res = await getActiveApiClient().getAdminDocContent(docLang.value, path)
    content.value = res.content
  } catch (err) {
    toast.showError(localizeApiError(err, t).banner)
  }
}

function switchLang(next: 'en' | 'jp'): void {
  docLang.value = next
  void loadList()
}

onMounted(() => {
  void loadList()
})
</script>

<template>
  <section class="page" data-testid="design-docs-view">
    <header class="page-header">
      <div>
        <h1 class="page-title">{{ t('docsViewer.title') }}</h1>
        <p class="page-subtitle">{{ t('docsViewer.subtitle') }}</p>
      </div>
      <div class="lang-switch">
        <button
          type="button"
          class="btn"
          :class="{ 'btn-primary': docLang === 'jp' }"
          data-testid="docs-lang-jp"
          @click="switchLang('jp')"
        >
          JP
        </button>
        <button
          type="button"
          class="btn"
          :class="{ 'btn-primary': docLang === 'en' }"
          data-testid="docs-lang-en"
          @click="switchLang('en')"
        >
          EN
        </button>
      </div>
    </header>

    <div class="docs-layout">
      <nav class="panel doc-list" :aria-busy="loading">
        <button
          v-for="item in docs"
          :key="item.path"
          type="button"
          class="doc-link"
          :class="{ active: selectedPath === item.path }"
          @click="openDoc(item.path)"
        >
          {{ item.path }}
        </button>
      </nav>
      <article class="panel doc-body">
        <pre v-if="content" class="doc-pre" data-testid="docs-content">{{ content }}</pre>
        <p v-else class="muted">{{ t('docsViewer.empty') }}</p>
      </article>
    </div>
  </section>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: var(--space-4);
  flex-wrap: wrap;
}
.page-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}
.page-subtitle {
  margin: var(--space-1) 0 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}
.lang-switch {
  display: flex;
  gap: var(--space-2);
}
.docs-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
  gap: var(--space-4);
  align-items: start;
}
@media (max-width: 56.25em) {
  .docs-layout {
    grid-template-columns: 1fr;
  }
}
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.doc-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}
.doc-link {
  text-align: left;
  border: 1px solid transparent;
  background: transparent;
  padding: var(--space-2);
  border-radius: var(--radius-sm);
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  cursor: pointer;
}
.doc-link.active {
  background: var(--color-bg-subtle);
  border-color: var(--color-border-default);
  font-weight: 700;
}
.doc-pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
}
.muted {
  color: var(--color-text-muted);
}
.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
}
.btn-primary {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
}
</style>
