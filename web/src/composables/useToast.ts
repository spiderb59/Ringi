import { ref } from 'vue'

export type ToastKind = 'success' | 'error'

export interface ToastItem {
  id: number
  kind: ToastKind
  message: string
}

const MAX_VISIBLE_TOASTS = 3
const DEFAULT_DISMISS_MS = 5000

const visibleToasts = ref<ToastItem[]>([])
const queuedToasts = ref<ToastItem[]>([])
const timers = new Map<number, ReturnType<typeof setTimeout>>()
let nextToastId = 1

function scheduleDismiss(id: number, durationMs: number): void {
  const timer = setTimeout(() => {
    dismissToast(id)
  }, durationMs)
  timers.set(id, timer)
}

function flushQueue(): void {
  while (visibleToasts.value.length < MAX_VISIBLE_TOASTS && queuedToasts.value.length > 0) {
    const next = queuedToasts.value.shift()
    if (!next) break
    visibleToasts.value.push(next)
    scheduleDismiss(next.id, DEFAULT_DISMISS_MS)
  }
}

export function pushToast(kind: ToastKind, message: string): number {
  const id = nextToastId++
  const item: ToastItem = { id, kind, message }
  if (visibleToasts.value.length < MAX_VISIBLE_TOASTS) {
    visibleToasts.value.push(item)
    scheduleDismiss(id, DEFAULT_DISMISS_MS)
  } else {
    queuedToasts.value.push(item)
  }
  return id
}

export function dismissToast(id: number): void {
  const timer = timers.get(id)
  if (timer !== undefined) {
    clearTimeout(timer)
    timers.delete(id)
  }
  const idx = visibleToasts.value.findIndex((item) => item.id === id)
  if (idx !== -1) {
    visibleToasts.value.splice(idx, 1)
    flushQueue()
    return
  }
  const qIdx = queuedToasts.value.findIndex((item) => item.id === id)
  if (qIdx !== -1) {
    queuedToasts.value.splice(qIdx, 1)
  }
}

export function clearToasts(): void {
  for (const timer of timers.values()) {
    clearTimeout(timer)
  }
  timers.clear()
  visibleToasts.value = []
  queuedToasts.value = []
}

export function useToast() {
  return {
    toasts: visibleToasts,
    showSuccess(message: string): number {
      return pushToast('success', message)
    },
    showError(message: string): number {
      return pushToast('error', message)
    },
    dismiss: dismissToast,
    clear: clearToasts,
  }
}
