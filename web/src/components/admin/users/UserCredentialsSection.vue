<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Locale } from '../../../api/client'

export interface UserCredentialsValue {
  email: string
  password: string
  display_name_ja: string
  display_name_en: string
  locale: Locale
}

const props = defineProps<{
  modelValue: UserCredentialsValue
  isEditing: boolean
  canManageUsers: boolean
  fieldErrors: Record<string, string>
}>()

const emit = defineEmits<{
  'update:modelValue': [next: UserCredentialsValue]
}>()

const { t } = useI18n()
const showPassword = ref(false)

function update<K extends keyof UserCredentialsValue>(
  key: K,
  value: UserCredentialsValue[K],
): void {
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}

function onTextInput(
  key: 'email' | 'password' | 'display_name_ja' | 'display_name_en',
  event: Event,
): void {
  if (event.target instanceof HTMLInputElement) {
    update(key, event.target.value)
  }
}

function onLocaleChange(event: Event): void {
  if (event.target instanceof HTMLSelectElement) {
    const val = event.target.value
    if (val === 'ja' || val === 'en') {
      update('locale', val)
    }
  }
}
</script>

<template>
  <label class="field">
    <span
      >{{ t('admin.users.emailLabel') }} <span v-if="!isEditing" aria-hidden="true">*</span></span
    >
    <input
      :value="modelValue.email"
      type="email"
      required
      autocomplete="off"
      :disabled="isEditing"
      :aria-invalid="Boolean(fieldErrors.email)"
      data-testid="user-input-email"
      @input="onTextInput('email', $event)"
    />
    <span v-if="fieldErrors.email" class="field-error" role="alert">{{ fieldErrors.email }}</span>
  </label>

  <label v-if="!isEditing" class="field">
    <span>{{ t('admin.users.passwordLabel') }} <span aria-hidden="true">*</span></span>
    <div class="password-row">
      <input
        :value="modelValue.password"
        :type="showPassword ? 'text' : 'password'"
        required
        minlength="12"
        maxlength="256"
        autocomplete="new-password"
        :aria-invalid="Boolean(fieldErrors.password)"
        data-testid="user-input-password"
        @input="onTextInput('password', $event)"
      />
      <button
        type="button"
        class="btn"
        :aria-pressed="showPassword"
        data-testid="user-toggle-password"
        @click="showPassword = !showPassword"
      >
        {{ showPassword ? t('common.hidePassword') : t('common.showPassword') }}
      </button>
    </div>
    <span v-if="fieldErrors.password" class="field-error" role="alert">
      {{ fieldErrors.password }}
    </span>
  </label>

  <label class="field">
    <span>{{ t('admin.users.nameJaLabel') }} <span aria-hidden="true">*</span></span>
    <input
      :value="modelValue.display_name_ja"
      type="text"
      required
      autocomplete="off"
      :disabled="!canManageUsers"
      :aria-invalid="Boolean(fieldErrors.display_name_ja)"
      data-testid="user-input-name-ja"
      @input="onTextInput('display_name_ja', $event)"
    />
    <span v-if="fieldErrors.display_name_ja" class="field-error" role="alert">
      {{ fieldErrors.display_name_ja }}
    </span>
  </label>

  <label class="field">
    <span>{{ t('admin.users.nameEnLabel') }} <span aria-hidden="true">*</span></span>
    <input
      :value="modelValue.display_name_en"
      type="text"
      required
      autocomplete="off"
      :disabled="!canManageUsers"
      :aria-invalid="Boolean(fieldErrors.display_name_en)"
      data-testid="user-input-name-en"
      @input="onTextInput('display_name_en', $event)"
    />
    <span v-if="fieldErrors.display_name_en" class="field-error" role="alert">
      {{ fieldErrors.display_name_en }}
    </span>
  </label>

  <label v-if="!isEditing" class="field">
    <span>{{ t('admin.users.localeLabel') }}</span>
    <select :value="modelValue.locale" @change="onLocaleChange">
      <option value="ja">JA</option>
      <option value="en">EN</option>
    </select>
  </label>
</template>

<style scoped>
.field {
  display: grid;
  gap: var(--space-1);
  font-size: var(--font-size-sm);
}
.field input,
.field select {
  width: 100%;
  background: var(--input-bg);
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
}
.password-row {
  display: flex;
  gap: var(--space-2);
}
.password-row input {
  flex: 1;
}
.field-error {
  font-size: var(--font-size-xs);
  color: var(--color-status-alert);
}
.btn {
  min-height: var(--size-control-min-h);
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  font-size: var(--font-size-sm);
  cursor: pointer;
}
.btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}
</style>
