import { computed, ref, watch, type Ref } from 'vue'

type Placement = 'above' | 'right'
const gutter = 8

function clamp(value: number, size: number, viewportSize: number) {
  return Math.max(gutter, Math.min(value, viewportSize - size - gutter))
}

export function useFloatingTooltip(
  anchor: Readonly<Ref<HTMLElement | null>>,
  panel: Readonly<Ref<HTMLElement | null>>,
  preferred: Placement = 'above'
) {
  const top = ref('')
  const left = ref('')
  const visible = ref(false)
  const style = computed(() => ({
    top: top.value,
    left: left.value,
    visibility: visible.value ? undefined : 'hidden' as const,
  }))
  const below = ref(false)
  const arrowLeft = ref('50%')

  watch([anchor, panel], ([trigger, tooltip], _, onCleanup) => {
    if (!trigger || !tooltip) return

    function updatePosition() {
      if (!trigger || !tooltip) return
      const rect = trigger.getBoundingClientRect()
      const { width, height } = tooltip.getBoundingClientRect()
      const viewportWidth = document.documentElement.clientWidth || window.innerWidth
      const viewportHeight = document.documentElement.clientHeight || window.innerHeight
      const center = rect.left + rect.width / 2
      const aboveSpace = rect.top - 2 * gutter
      const belowSpace = viewportHeight - rect.bottom - 2 * gutter
      below.value = height > aboveSpace && belowSpace > aboveSpace

      let x = center - width / 2
      let y = below.value ? rect.bottom + gutter : rect.top - height - gutter
      if (preferred === 'right') {
        const rightSpace = viewportWidth - rect.right - 2 * gutter
        const leftSpace = rect.left - 2 * gutter
        x = width > rightSpace && leftSpace > rightSpace
          ? rect.left - width - gutter
          : rect.right + gutter
        y = rect.top + (rect.height - height) / 2
      }

      x = clamp(x, width, viewportWidth)
      arrowLeft.value = `${clamp(center - x, 0, width)}px`
      top.value = `${clamp(y, height, viewportHeight)}px`
      left.value = `${x}px`
      visible.value = rect.right >= 0 && rect.left <= viewportWidth &&
        rect.bottom >= 0 && rect.top <= viewportHeight
    }

    updatePosition()
    window.addEventListener('resize', updatePosition)
    window.addEventListener('scroll', updatePosition, true)
    const observer = typeof ResizeObserver === 'function' ? new ResizeObserver(updatePosition) : null
    observer?.observe(trigger)
    observer?.observe(tooltip)
    onCleanup(() => {
      observer?.disconnect()
      window.removeEventListener('resize', updatePosition)
      window.removeEventListener('scroll', updatePosition, true)
    })
  }, { flush: 'post' })

  return { style, below, arrowLeft }
}
