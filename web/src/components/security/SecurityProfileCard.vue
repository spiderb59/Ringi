<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AuthMeResponse, DepartmentTier } from '../../api/client'
import { useLocalized } from '../../composables/useLocalized'

const props = defineProps<{
  user: AuthMeResponse
}>()

const { t } = useI18n()
const { pick } = useLocalized()

const displayName = computed(() => pick(props.user, 'display_name'))
const departmentName = computed(
  () => `${pick(props.user, 'department_name')} (${props.user.department_code})`,
)

function formatTier(tier: DepartmentTier): string {
  if (tier === 'department_head') return t('security.tierDepartmentHead')
  if (tier === 'manager') return t('security.tierManager')
  return t('security.tierEmployee')
}
</script>

<template>
  <section class="panel-card" aria-labelledby="profile-heading">
    <h3 id="profile-heading" class="section-heading">{{ t('security.profileHeading') }}</h3>
    <p class="profile-identity">
      <strong>{{ displayName }}</strong>
      <span class="mono-text">{{ user.email }}</span>
    </p>
    <dl class="profile-grid">
      <div class="profile-item">
        <dt>{{ t('security.departmentField') }}</dt>
        <dd>{{ departmentName }}</dd>
      </div>
      <div class="profile-item">
        <dt>{{ t('security.tierField') }}</dt>
        <dd>{{ formatTier(user.department_tier) }}</dd>
      </div>
      <div class="profile-item">
        <dt>{{ t('security.authMethodField') }}</dt>
        <dd>
          {{
            user.auth_method === 'passkey'
              ? t('security.methodPasskey')
              : t('security.methodEmailOtp')
          }}
        </dd>
      </div>
      <div class="profile-item">
        <dt>{{ t('security.rolesField') }}</dt>
        <dd>
          <span v-if="user.roles.length === 0" class="muted-text">
            {{ t('security.noRoles') }}
          </span>
          <span v-for="role in user.roles" :key="role" class="chip-badge">
            {{ role }}
          </span>
        </dd>
      </div>
    </dl>
  </section>
</template>

<style scoped>
.panel-card {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.section-heading {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--font-size-lg);
  color: var(--color-text-primary);
}

.profile-identity {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: var(--space-3);
  margin: 0 0 var(--space-4);
}

.mono-text {
  font-family: var(--font-mono);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.muted-text {
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.profile-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(var(--size-menu-min), 1fr));
  gap: var(--space-4);
  margin: 0;
  padding-top: var(--space-4);
  border-top: var(--table-border-line);
}

.profile-item dt {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  margin-bottom: var(--space-1);
}

.profile-item dd {
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-1);
  font-size: var(--font-size-sm);
}

.chip-badge {
  display: inline-flex;
  align-items: center;
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  background: var(--badge-bg);
  color: var(--badge-fg);
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
}
</style>
