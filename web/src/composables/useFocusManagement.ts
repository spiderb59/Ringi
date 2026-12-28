import { nextTick, onMounted, type Ref } from 'vue'

const FOCUSABLE_SELECTOR =
  'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

export function focusElement(target: Ref<HTMLElement | null>): void {
  void nextTick(() => {
    target.value?.focus()
  })
}

export function useInitialFocus(target: Ref<HTMLElement | null>): void {
  onMounted(() => {
    focusElement(target)
  })
}

export function getFocusableElements(container: HTMLElement | null): HTMLElement[] {
  if (!container) return []
  return Array.from(container.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR))
}

/**
 * Traps Tab / Shift+Tab focus cycling inside a modal dialog container.
 */
export function trapDialogTabKey(container: HTMLElement | null, event: KeyboardEvent): void {
  if (event.key !== 'Tab') return
  const focusable = getFocusableElements(container)
  if (focusable.length === 0) return
  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (!first || !last) return
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first.focus()
  }
}
