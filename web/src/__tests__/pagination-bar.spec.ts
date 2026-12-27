import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import en from '../i18n/en.json'
import ja from '../i18n/ja.json'
import PaginationBar from '../components/ui/PaginationBar.vue'

function mountBar(props: { total: number; limit: number; offset: number }) {
  const i18n = createI18n({
    legacy: false,
    locale: 'en',
    fallbackLocale: 'en',
    messages: { en, ja },
  })
  return mount(PaginationBar, {
    props,
    global: { plugins: [i18n] },
  })
}

describe('PaginationBar', () => {
  it('disables prev on first page, enables next, and marks page 1 aria-current', async () => {
    const wrapper = mountBar({ total: 35, limit: 10, offset: 0 })

    expect(wrapper.get('[data-testid="pagination-summary"]').text()).toBe('Showing 1-10 of 35')
    expect(
      (wrapper.get('[data-testid="pagination-prev"]').element as HTMLButtonElement).disabled,
    ).toBe(true)
    expect(
      (wrapper.get('[data-testid="pagination-next"]').element as HTMLButtonElement).disabled,
    ).toBe(false)
    expect(wrapper.get('[data-testid="pagination-page-1"]').attributes('aria-current')).toBe('page')
    expect(
      wrapper.get('[data-testid="pagination-page-2"]').attributes('aria-current'),
    ).toBeUndefined()

    await wrapper.get('[data-testid="pagination-next"]').trigger('click')
    expect(wrapper.emitted('update:page')).toEqual([[2]])
  })

  it('disables next on last page, enables prev, and marks last page aria-current', async () => {
    const wrapper = mountBar({ total: 35, limit: 10, offset: 30 })

    expect(wrapper.get('[data-testid="pagination-summary"]').text()).toBe('Showing 31-35 of 35')
    expect(
      (wrapper.get('[data-testid="pagination-prev"]').element as HTMLButtonElement).disabled,
    ).toBe(false)
    expect(
      (wrapper.get('[data-testid="pagination-next"]').element as HTMLButtonElement).disabled,
    ).toBe(true)
    expect(wrapper.get('[data-testid="pagination-page-4"]').attributes('aria-current')).toBe('page')

    await wrapper.get('[data-testid="pagination-prev"]').trigger('click')
    expect(wrapper.emitted('update:page')).toEqual([[3]])
  })

  it('shows empty summary and disables both prev and next when total is 0', () => {
    const wrapper = mountBar({ total: 0, limit: 10, offset: 0 })

    expect(wrapper.get('[data-testid="pagination-summary"]').text()).toBe('Showing 0 results')
    expect(
      (wrapper.get('[data-testid="pagination-prev"]').element as HTMLButtonElement).disabled,
    ).toBe(true)
    expect(
      (wrapper.get('[data-testid="pagination-next"]').element as HTMLButtonElement).disabled,
    ).toBe(true)
    expect(wrapper.get('[data-testid="pagination-page-1"]').attributes('aria-current')).toBe('page')
  })

  it('emits update:limit when page size changes', async () => {
    const wrapper = mountBar({ total: 50, limit: 10, offset: 0 })

    await wrapper.get('[data-testid="pagination-size"]').setValue('20')
    expect(wrapper.emitted('update:limit')).toEqual([[20]])
  })
})
