<script setup lang="ts">
import { onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDesignDocs } from '../../composables/useDesignDocs'

const { t } = useI18n()
const docsState = useDesignDocs()

onMounted(() => {
  void docsState.loadList()
})
</script>

<template>
  <section class="page" data-testid="design-docs-view">
    <header class="page-header">
      <div>
        <h1 class="page-title">{{ t('docsViewer.title') }}</h1>
        <p class="page-subtitle">{{ t('docsViewer.subtitle') }}</p>
      </div>
      <div class="lang-switch" role="group" :aria-label="t('app.localeLabel')">
        <button
          type="button"
          class="btn"
          :class="{ 'btn-primary': docsState.docLang.value === 'jp' }"
          :aria-pressed="docsState.docLang.value === 'jp'"
          data-testid="docs-lang-jp"
          @click="docsState.switchLang('jp')"
        >
          JP
        </button>
        <button
          type="button"
          class="btn"
          :class="{ 'btn-primary': docsState.docLang.value === 'en' }"
          :aria-pressed="docsState.docLang.value === 'en'"
          data-testid="docs-lang-en"
          @click="docsState.switchLang('en')"
        >
          EN
        </button>
      </div>
    </header>

    <div v-if="docsState.loadError.value" class="panel error-panel" role="alert">
      <p>{{ docsState.loadError.value }}</p>
      <button type="button" class="btn" @click="docsState.loadList">{{ t('admin.retry') }}</button>
    </div>

    <div class="docs-layout">
      <nav
        class="panel doc-list"
        :aria-label="t('docsViewer.title')"
        :aria-busy="docsState.loading.value"
      >
        <p v-if="docsState.loading.value && docsState.docs.value.length === 0" class="muted">
          {{ t('workflow.loading') }}
        </p>
        <button
          v-for="item in docsState.docs.value"
          :key="item.path"
          type="button"
          class="doc-link"
          :class="{ active: docsState.selectedPath.value === item.path }"
          :aria-current="docsState.selectedPath.value === item.path ? 'true' : undefined"
          @click="docsState.openDoc(item.path)"
        >
          {{ item.path }}
        </button>
      </nav>
      <article class="panel doc-body">
        <pre v-if="docsState.content.value" class="doc-pre" data-testid="docs-content">{{
          docsState.content.value
        }}</pre>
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
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.error-panel {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-3);
  border-color: var(--color-border-alert);
  color: var(--color-status-alert);
}
.error-panel p {
  margin: 0;
}
.doc-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}
.doc-link {
  text-align: left;
  border: var(--border-width-thin) solid transparent;
  background: transparent;
  color: var(--color-text-primary);
  padding: var(--space-2);
  border-radius: var(--radius-sm);
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  cursor: pointer;
}
.doc-link:hover {
  background: var(--color-bg-subtle);
}
.doc-link.active {
  background: var(--color-bg-subtle);
  border-color: var(--color-border-default);
  color: var(--color-text-accent);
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
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}
.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-family: var(--font-ui);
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
