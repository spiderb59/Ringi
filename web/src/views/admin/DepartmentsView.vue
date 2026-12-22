<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ApiClientError,
  getActiveApiClient,
  type AdminDepartmentDetail,
  type DepartmentTier,
  type TierLabelsResponse,
  type UserDirectoryItem,
} from '../../api/client'

const { t, locale } = useI18n()

const departments = ref<AdminDepartmentDetail[]>([])
const directory = ref<UserDirectoryItem[]>([])
const loading = ref(true)
const loadError = ref<string | null>(null)
const notice = ref<string | null>(null)
const actionError = ref<string | null>(null)
const saving = ref(false)
const savingTierLabels = ref(false)
const editingId = ref<string | null>(null)
const confirmDeleteId = ref<string | null>(null)
const deletingId = ref<string | null>(null)

const form = reactive({
  code: '',
  name_ja: '',
  name_en: '',
  primary_section_chief_id: '',
  primary_department_head_id: '',
  is_active: true,
})

const tiers: DepartmentTier[] = ['employee', 'manager', 'department_head']
const tierForm = reactive<TierLabelsResponse>({
  employee: { ja: '', en: '' },
  manager: { ja: '', en: '' },
  department_head: { ja: '', en: '' },
})

function errorMessage(err: unknown, fallbackKey: string): string {
  if (err instanceof ApiClientError) {
    return err.message
  }
  return t(fallbackKey)
}

function resetForm(): void {
  editingId.value = null
  form.code = ''
  form.name_ja = ''
  form.name_en = ''
  form.primary_section_chief_id = ''
  form.primary_department_head_id = ''
  form.is_active = true
}

function startEdit(dept: AdminDepartmentDetail): void {
  editingId.value = dept.id
  form.code = dept.code
  form.name_ja = dept.name_ja
  form.name_en = dept.name_en
  form.primary_section_chief_id = dept.primary_section_chief_id ?? ''
  form.primary_department_head_id = dept.primary_department_head_id ?? ''
  form.is_active = dept.is_active
  actionError.value = null
  notice.value = null
}

function candidatesFor(deptId: string | null, tier: DepartmentTier): UserDirectoryItem[] {
  if (!deptId) return []
  return directory.value.filter((u) => u.department_id === deptId && u.department_tier === tier)
}

function userDisplayName(u: UserDirectoryItem): string {
  return locale.value === 'ja' ? u.display_name_ja : u.display_name_en
}

function tierKeyLabel(tier: DepartmentTier): string {
  if (tier === 'employee') return t('security.tierEmployee')
  if (tier === 'manager') return t('security.tierManager')
  return t('security.tierDepartmentHead')
}

function applyTierLabels(data: TierLabelsResponse): void {
  tierForm.employee = { ...data.employee }
  tierForm.manager = { ...data.manager }
  tierForm.department_head = { ...data.department_head }
}

async function loadAll(): Promise<void> {
  loading.value = true
  loadError.value = null
  try {
    const client = getActiveApiClient()
    const [deptRes, dirRes, tierRes] = await Promise.all([
      client.listAdminDepartments(),
      client.listUserDirectory(),
      client.getTierLabels(),
    ])
    departments.value = deptRes.departments
    directory.value = dirRes.users
    applyTierLabels(tierRes)
  } catch (err) {
    loadError.value = errorMessage(err, 'admin.departments.loadError')
  } finally {
    loading.value = false
  }
}

async function handleSave(): Promise<void> {
  saving.value = true
  actionError.value = null
  notice.value = null
  try {
    const client = getActiveApiClient()
    const common = {
      name_ja: form.name_ja.trim(),
      name_en: form.name_en.trim(),
      primary_section_chief_id: form.primary_section_chief_id || null,
      primary_department_head_id: form.primary_department_head_id || null,
      is_active: form.is_active,
    }
    if (editingId.value) {
      await client.updateDepartment(editingId.value, common)
      notice.value = t('admin.departments.updatedNotice')
    } else {
      await client.createDepartment({
        code: form.code.trim(),
        ...common,
      })
      notice.value = t('admin.departments.createdNotice')
    }
    resetForm()
    await loadAll()
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.departments.saveError')
  } finally {
    saving.value = false
  }
}

async function handleDelete(deptId: string): Promise<void> {
  deletingId.value = deptId
  actionError.value = null
  notice.value = null
  try {
    await getActiveApiClient().deleteDepartment(deptId)
    confirmDeleteId.value = null
    if (editingId.value === deptId) resetForm()
    notice.value = t('admin.departments.deletedNotice')
    await loadAll()
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.departments.deleteError')
  } finally {
    deletingId.value = null
  }
}

async function handleSaveTierLabels(): Promise<void> {
  savingTierLabels.value = true
  actionError.value = null
  notice.value = null
  try {
    const updated = await getActiveApiClient().updateTierLabels({
      employee: { ja: tierForm.employee.ja.trim(), en: tierForm.employee.en.trim() },
      manager: { ja: tierForm.manager.ja.trim(), en: tierForm.manager.en.trim() },
      department_head: {
        ja: tierForm.department_head.ja.trim(),
        en: tierForm.department_head.en.trim(),
      },
    })
    applyTierLabels(updated)
    notice.value = t('admin.departments.tierLabelsSavedNotice')
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.departments.tierLabelsError')
  } finally {
    savingTierLabels.value = false
  }
}

onMounted(loadAll)
</script>

<template>
  <section class="admin-view" data-testid="admin-departments-view">
    <header class="view-header">
      <h2>{{ t('admin.departments.heading') }}</h2>
      <p class="view-description">{{ t('admin.departments.description') }}</p>
    </header>

    <div v-if="notice" class="notice-banner" role="status" data-testid="departments-notice">
      {{ notice }}
    </div>
    <div v-if="actionError" class="error-banner" role="alert" data-testid="departments-error">
      {{ actionError }}
    </div>

    <div v-if="loading" class="panel" aria-live="polite">{{ t('admin.loading') }}</div>
    <div v-else-if="loadError" class="panel" role="alert">
      <p>{{ loadError }}</p>
      <button type="button" class="btn" @click="loadAll">{{ t('admin.retry') }}</button>
    </div>
    <template v-else>
      <div class="panel">
        <p v-if="departments.length === 0" class="muted">{{ t('admin.departments.empty') }}</p>
        <div v-else class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th>{{ t('admin.departments.codeLabel') }}</th>
                <th>{{ t('admin.departments.nameJaLabel') }}</th>
                <th>{{ t('admin.departments.nameEnLabel') }}</th>
                <th>{{ t('admin.departments.memberCountLabel') }}</th>
                <th>{{ t('admin.departments.headsCountLabel') }}</th>
                <th>{{ t('admin.active') }}</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="dept in departments" :key="dept.id" :data-testid="`dept-row-${dept.code}`">
                <td class="mono">{{ dept.code }}</td>
                <td>{{ dept.name_ja }}</td>
                <td>{{ dept.name_en }}</td>
                <td>{{ dept.member_count }}</td>
                <td>{{ dept.department_heads?.length ?? 0 }}</td>
                <td>
                  <span class="status-pill" :class="{ 'status-pill-inactive': !dept.is_active }">
                    {{ dept.is_active ? t('admin.active') : t('admin.inactive') }}
                  </span>
                </td>
                <td class="row-actions">
                  <button
                    type="button"
                    class="btn btn-sm"
                    :data-testid="`dept-edit-${dept.code}`"
                    @click="startEdit(dept)"
                  >
                    {{ t('admin.edit') }}
                  </button>
                  <template v-if="confirmDeleteId === dept.id">
                    <button
                      type="button"
                      class="btn btn-sm btn-danger"
                      :disabled="deletingId === dept.id"
                      :data-testid="`dept-confirm-delete-${dept.code}`"
                      @click="handleDelete(dept.id)"
                    >
                      {{ deletingId === dept.id ? t('admin.deleting') : t('admin.confirmDelete') }}
                    </button>
                    <button type="button" class="btn btn-sm" @click="confirmDeleteId = null">
                      {{ t('admin.cancel') }}
                    </button>
                  </template>
                  <button
                    v-else
                    type="button"
                    class="btn btn-sm"
                    :data-testid="`dept-delete-${dept.code}`"
                    @click="confirmDeleteId = dept.id"
                  >
                    {{ t('admin.delete') }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <form class="panel form-grid" data-testid="department-form" @submit.prevent="handleSave">
        <h3>
          {{
            editingId ? t('admin.departments.editHeading') : t('admin.departments.createHeading')
          }}
        </h3>
        <label class="field">
          <span>{{ t('admin.departments.codeLabel') }}</span>
          <input
            v-model="form.code"
            type="text"
            required
            :disabled="editingId !== null"
            data-testid="dept-input-code"
          />
        </label>
        <label class="field">
          <span>{{ t('admin.departments.nameJaLabel') }}</span>
          <input v-model="form.name_ja" type="text" required data-testid="dept-input-name-ja" />
        </label>
        <label class="field">
          <span>{{ t('admin.departments.nameEnLabel') }}</span>
          <input v-model="form.name_en" type="text" required data-testid="dept-input-name-en" />
        </label>
        <label v-if="editingId" class="field">
          <span>{{ t('admin.departments.primaryChiefLabel') }}</span>
          <select v-model="form.primary_section_chief_id" data-testid="dept-select-chief">
            <option value="">{{ t('admin.none') }}</option>
            <option
              v-for="u in candidatesFor(editingId, 'manager')"
              :key="u.id"
              :value="u.id"
            >
              {{ userDisplayName(u) }}
            </option>
          </select>
        </label>
        <label v-if="editingId" class="field">
          <span>{{ t('admin.departments.primaryHeadLabel') }}</span>
          <select v-model="form.primary_department_head_id" data-testid="dept-select-head">
            <option value="">{{ t('admin.none') }}</option>
            <option
              v-for="u in candidatesFor(editingId, 'department_head')"
              :key="u.id"
              :value="u.id"
            >
              {{ userDisplayName(u) }}
            </option>
          </select>
        </label>
        <label class="checkbox-field">
          <input v-model="form.is_active" type="checkbox" />
          <span>{{ t('admin.departments.activeLabel') }}</span>
        </label>
        <div class="form-actions">
          <button
            type="submit"
            class="btn btn-primary"
            :disabled="saving"
            data-testid="dept-submit"
          >
            {{
              saving
                ? t('admin.saving')
                : editingId
                  ? t('admin.save')
                  : t('admin.departments.createButton')
            }}
          </button>
          <button v-if="editingId" type="button" class="btn" @click="resetForm">
            {{ t('admin.cancel') }}
          </button>
        </div>
      </form>

      <form class="panel form-grid" data-testid="tier-labels-form" @submit.prevent="handleSaveTierLabels">
        <h3>{{ t('admin.departments.tierLabelsHeading') }}</h3>
        <p class="view-description">{{ t('admin.departments.tierLabelsDescription') }}</p>
        <div v-for="tier in tiers" :key="tier" class="tier-row">
          <strong class="tier-title">{{ tierKeyLabel(tier) }}</strong>
          <label class="field">
            <span>{{ t('admin.departments.tierJaLabel') }}</span>
            <input
              v-model="tierForm[tier].ja"
              type="text"
              :data-testid="`tier-input-${tier}-ja`"
            />
          </label>
          <label class="field">
            <span>{{ t('admin.departments.tierEnLabel') }}</span>
            <input
              v-model="tierForm[tier].en"
              type="text"
              :data-testid="`tier-input-${tier}-en`"
            />
          </label>
        </div>
        <div class="form-actions">
          <button
            type="submit"
            class="btn btn-primary"
            :disabled="savingTierLabels"
            data-testid="tier-labels-submit"
          >
            {{ savingTierLabels ? t('admin.saving') : t('admin.departments.saveTierLabelsButton') }}
          </button>
        </div>
      </form>
    </template>
  </section>
</template>

<style scoped>
.admin-view {
  display: grid;
  gap: var(--space-4);
}
.view-header h2,
.panel h3 {
  margin: 0 0 var(--space-1);
}
.view-description,
.muted {
  margin: 0;
  color: var(--color-text-secondary);
}
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.notice-banner {
  background: var(--badge-bg);
  color: var(--badge-fg);
  border: 1px solid var(--card-border);
  border-radius: var(--button-radius);
  padding: var(--space-3);
}
.error-banner {
  background: var(--badge-bg);
  color: var(--badge-alert-fg);
  border: 1px solid var(--badge-alert-fg);
  border-radius: var(--button-radius);
  padding: var(--space-3);
}
.table-wrap {
  overflow-x: auto;
}
.data-table {
  width: 100%;
  border-collapse: collapse;
}
.data-table th,
.data-table td {
  text-align: left;
  padding: var(--space-2) var(--space-3);
  border-bottom: 1px solid var(--card-border);
}
.mono {
  font-family: var(--font-mono);
}
.row-actions,
.form-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
}
.form-grid {
  display: grid;
  gap: var(--space-3);
}
.field {
  display: grid;
  gap: var(--space-1);
}
.field input,
.field select {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
}
.checkbox-field {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}
.tier-row {
  display: grid;
  gap: var(--space-2);
  padding: var(--space-3);
  border: 1px solid var(--card-border);
  border-radius: var(--button-radius);
}
.status-pill {
  display: inline-block;
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  color: var(--badge-fg);
  font-size: var(--font-size-sm);
}
.status-pill-inactive {
  color: var(--badge-alert-fg);
}
.btn {
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  cursor: pointer;
}
.btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}
.btn-primary {
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border-color: var(--button-primary-bg);
}
.btn-danger {
  color: var(--badge-alert-fg);
  border-color: var(--badge-alert-fg);
}
.btn-sm {
  padding: var(--space-1) var(--space-2);
  font-size: var(--font-size-sm);
}
</style>
