import { computed, onUnmounted, ref } from 'vue'

export function useRetryCooldown() {
  const remainingSeconds = ref(0)
  let timer: ReturnType<typeof setInterval> | null = null

  function clear(): void {
    if (timer !== null) {
      clearInterval(timer)
      timer = null
    }
    remainingSeconds.value = 0
  }

  function start(seconds: number | null): void {
    clear()
    if (seconds === null || !Number.isFinite(seconds) || seconds <= 0) {
      return
    }
    remainingSeconds.value = Math.ceil(seconds)
    timer = setInterval(() => {
      if (remainingSeconds.value <= 1) {
        clear()
      } else {
        remainingSeconds.value -= 1
      }
    }, 1000)
  }

  const isCoolingDown = computed(() => remainingSeconds.value > 0)

  onUnmounted(clear)

  return {
    remainingSeconds,
    isCoolingDown,
    start,
    clear,
  }
}
