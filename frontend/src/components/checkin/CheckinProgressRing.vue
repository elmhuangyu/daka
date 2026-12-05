<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from '../../i18n'

const props = defineProps<{
  done: number
  total: number
}>()

const { t } = useI18n()

const pct = computed(() =>
  props.total > 0 ? Math.min(100, Math.round((props.done / props.total) * 100)) : 0,
)

const valueText = computed(() =>
  t('checkin.progressValueText', { done: props.done, total: props.total, pct: pct.value }),
)

const progressEl = ref<HTMLProgressElement | null>(null)
const pop = ref(false)

let observer: MutationObserver | null = null

function syncCustomProp(el: HTMLProgressElement) {
  el.style.setProperty('--value', el.getAttribute('value') ?? '0')
}

onMounted(() => {
  const el = progressEl.value
  if (!el) return
  const supportsTypedAttr =
    typeof CSS !== 'undefined' &&
    typeof CSS.supports === 'function' &&
    CSS.supports('width: attr(value type(<number>))')
  if (!supportsTypedAttr) {
    syncCustomProp(el)
    observer = new MutationObserver(() => syncCustomProp(el))
    observer.observe(el, { attributes: true, attributeFilter: ['value'] })
  }
})

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
})

watch(pct, (next, prev) => {
  if (next <= prev) return
  pop.value = false
  requestAnimationFrame(() => {
    pop.value = true
  })
})
</script>

<template>
  <div
    class="progress-ring-wrapper"
    :class="{ 'ring-pop': pop, 'ring-complete': total > 0 && pct >= 100 }"
    @animationend="pop = false"
  >
    <progress
      ref="progressEl"
      class="progress-ring"
      :value="pct"
      max="100"
      :aria-label="t('checkin.progressLabel')"
      :aria-valuetext="valueText"
      data-testid="checkin-progress"
    ></progress>
    <div
      class="progress-ring-content flex flex-col items-center justify-center text-center pointer-events-none"
      aria-hidden="true"
    >
      <span class="text-2xl font-extrabold tracking-tight tabular-nums leading-none">
        {{ pct }}%
      </span>
      <span
        v-if="total > 0"
        class="mt-1 text-xs font-medium text-base-content/65 tabular-nums"
        data-testid="checkin-progress-count"
      >
        {{ done }} / {{ total }}
      </span>
    </div>
  </div>
</template>

<style scoped>
@property --value {
  syntax: '<number>';
  inherits: true;
  initial-value: 0;
}

.progress-ring-wrapper {
  position: relative;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}

progress.progress-ring {
  --size: 120px;
  --thickness: 12px;
  --track-color: color-mix(in oklab, var(--color-base-content) 10%, transparent);
  --fill-color: var(--color-primary);
  --value: attr(value type(<number>));

  appearance: none;
  width: var(--size);
  height: var(--size);
  border-radius: 50%;
  background: conic-gradient(var(--fill-color) calc(var(--value) * 1%), var(--track-color) 0);
  background-clip: border-area;
  border: var(--thickness) solid transparent;
  background-origin: border-box;
  transition:
    --value 0s ease-out,
    filter 0.25s ease;
}

@media (prefers-reduced-motion: no-preference) {
  progress.progress-ring {
    transition-duration: 0.45s, 0.25s;
  }
}

progress.progress-ring[value='100'] {
  --fill-color: var(--color-success);
}

.ring-complete progress.progress-ring {
  filter: drop-shadow(0 0 10px color-mix(in oklab, var(--color-success) 30%, transparent));
}

@media (forced-colors: active) {
  progress.progress-ring {
    forced-color-adjust: none;
    --fill-color: CanvasText;
    --track-color: Canvas;
  }
}

@supports not (background-clip: border-area) {
  progress.progress-ring {
    mask-image: radial-gradient(
      transparent calc(50% - var(--thickness)),
      black calc(50% - var(--thickness) + 0.5px)
    );
    border: 0;
  }
}

progress.progress-ring::-webkit-progress-bar,
progress.progress-ring::-webkit-progress-value {
  display: none;
  background: none;
}

progress.progress-ring::-moz-progress-bar {
  display: none;
  background: none;
}

.progress-ring-content {
  position: absolute;
}

@media (prefers-reduced-motion: no-preference) {
  .ring-pop {
    animation: checkin-ring-pop 0.36s cubic-bezier(0.34, 1.56, 0.64, 1);
  }
}

@keyframes checkin-ring-pop {
  0% {
    transform: scale(1);
  }
  45% {
    transform: scale(1.05);
  }
  100% {
    transform: scale(1);
  }
}
</style>
