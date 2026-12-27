<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'

const { t } = useI18n()
</script>

<template>
  <section class="not-found" data-testid="not-found-view">
    <p class="not-found-code" aria-hidden="true">404</p>
    <h1 class="not-found-heading">{{ t('notFound.heading') }}</h1>
    <p class="not-found-description">{{ t('notFound.description') }}</p>
    <RouterLink :to="{ name: 'account-security' }" class="back-link" data-testid="not-found-back">
      {{ t('notFound.backLink') }}
    </RouterLink>
  </section>
</template>

<style scoped>
.not-found {
  max-width: var(--size-auth-card);
  padding: var(--space-8);
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
}

.not-found-code {
  margin: 0 0 var(--space-2);
  font-family: var(--font-mono);
  font-size: var(--font-size-2xl);
  font-weight: 700;
  color: var(--color-text-muted);
}

.not-found-heading {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}

.not-found-description {
  margin: 0 0 var(--space-6);
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
}

.back-link {
  display: inline-block;
  padding: var(--button-padding-y) var(--button-padding-x);
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border-radius: var(--button-radius);
  font-size: var(--font-size-sm);
  font-weight: 600;
  text-decoration: none;
}
</style>
