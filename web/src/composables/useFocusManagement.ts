import { nextTick, onMounted, type Ref } from 'vue'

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
