<script setup lang="ts">
import { computed, ref, useId, useTemplateRef, watch } from 'vue'
import { useFloatingTooltip } from '@/composables/useFloatingTooltip'

const props = withDefaults(defineProps<{
  content?: string
  trigger?: 'hover' | 'click'
  widthClass?: string
}>(), {
  trigger: 'hover',
  widthClass: 'w-64',
})

const show = ref(false)
const triggerRef = useTemplateRef<HTMLElement>('trigger')
const tooltipRef = useTemplateRef<HTMLElement>('tooltip')
const tooltipId = useId()
const { style: tooltipStyle, below, arrowLeft } = useFloatingTooltip(
  computed(() => show.value ? triggerRef.value : null),
  tooltipRef,
)

function openTooltip() {
  show.value = true
}

function closeTooltip() {
  show.value = false
}

function onEnter() {
  if (props.trigger !== 'hover') return
  openTooltip()
}

function onLeave(event: MouseEvent) {
  if (props.trigger !== 'hover') return
  if (event.relatedTarget instanceof Node && tooltipRef.value?.contains(event.relatedTarget)) return
  if (triggerRef.value?.contains(document.activeElement)) return
  closeTooltip()
}

function onTooltipLeave(event: MouseEvent) {
  if (event.relatedTarget instanceof Node && triggerRef.value?.contains(event.relatedTarget)) return
  if (props.trigger === 'hover' && !triggerRef.value?.contains(document.activeElement)) closeTooltip()
}

function onClick(event: MouseEvent) {
  if (props.trigger !== 'click') return
  event.stopPropagation()
  if (show.value) {
    closeTooltip()
    return
  }
  openTooltip()
}

function onDocumentClick(event: MouseEvent) {
  if (props.trigger !== 'click' || !show.value) return
  const target = event.target as Node | null
  if (!target) return
  if (triggerRef.value?.contains(target) || tooltipRef.value?.contains(target)) return
  closeTooltip()
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    closeTooltip()
  }
}

watch(show, (visible, _, onCleanup) => {
  if (!visible) return
  document.addEventListener('click', onDocumentClick, true)
  document.addEventListener('keydown', onDocumentKeydown)
  onCleanup(() => {
    document.removeEventListener('click', onDocumentClick, true)
    document.removeEventListener('keydown', onDocumentKeydown)
  })
})
</script>

<template>
  <span
    ref="trigger"
    class="group relative ml-1 inline-flex items-center align-middle"
    :tabindex="props.trigger === 'hover' && !$slots.trigger ? 0 : undefined"
    :aria-describedby="show ? tooltipId : undefined"
    @mouseenter="onEnter"
    @mouseleave="onLeave"
    @focusin="onEnter"
    @focusout="props.trigger === 'hover' && closeTooltip()"
    @click="onClick"
  >
    <!-- Trigger Icon -->
    <slot name="trigger">
      <svg
        class="h-4 w-4 cursor-help text-gray-400 transition-colors hover:text-primary-600 dark:text-gray-500 dark:hover:text-primary-400"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
        stroke-width="2"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
        />
      </svg>
    </slot>

    <!-- Teleport to body to escape modal overflow clipping -->
    <Teleport to="body">
      <div
        ref="tooltip"
        v-show="show"
        :id="tooltipId"
        role="tooltip"
        :class="[
          'fixed z-[99999] rounded-lg bg-gray-900 text-xs leading-relaxed text-white shadow-xl ring-1 ring-white/10 before:absolute before:inset-x-0 before:h-2.5 dark:bg-gray-800',
          below ? 'before:bottom-full' : 'before:top-full',
          props.widthClass,
        ]"
        :style="{ ...tooltipStyle, maxWidth: 'min(100% - 16px, 32rem)' }"
        @mouseleave="onTooltipLeave"
      >
        <button
          v-if="props.trigger === 'click'"
          type="button"
          class="absolute right-1.5 top-1.5 rounded p-1 text-gray-300 transition-colors hover:bg-white/10 hover:text-white"
          aria-label="Close"
          @click.stop="closeTooltip"
        >
          <svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
        <div class="max-h-[calc(100dvh-1rem)] overflow-auto p-3 [overflow-wrap:anywhere]" :class="{ 'pr-8': props.trigger === 'click' }">
          <slot>{{ content }}</slot>
        </div>
        <div
          :class="['pointer-events-none absolute h-2 w-2 -translate-x-1/2 rotate-45 bg-gray-900 dark:bg-gray-800', below ? '-top-1' : '-bottom-1']"
          :style="{ left: arrowLeft }"
        ></div>
      </div>
    </Teleport>
  </span>
</template>
