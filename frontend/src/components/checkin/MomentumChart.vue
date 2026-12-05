<script setup lang="ts">
import { computed, ref } from 'vue'
import { Icon } from '@iconify/vue'
import type { CalendarDay } from '../../api'
import { formatCustomDate, weekdayName } from '../../i18n/format'
import { useI18n } from '../../i18n'

const props = defineProps<{
  days: CalendarDay[]
  today: string
  redact: boolean
  loading?: boolean
}>()

const { t } = useI18n()

const activeDate = ref<string | null>(null)

function ratioOf(d: CalendarDay): number {
  if (d.due_count <= 0) return 0
  return Math.min(1, d.done_count / d.due_count)
}

function stateOf(d: CalendarDay): 'done' | 'partial' | 'none' | 'off' {
  if (d.due_count <= 0) return 'off'
  if (d.done_count >= d.due_count) return 'done'
  if (d.done_count > 0 || d.partial_count > 0) return 'partial'
  return 'none'
}

function dayAriaLabel(d: CalendarDay): string {
  const dateText = formatCustomDate(d.date)
  if (props.redact) {
    return t('checkin.chart.redacted', { date: dateText })
  }
  if (d.due_count <= 0) {
    return t('checkin.chart.dayOff', { date: dateText })
  }
  return t('checkin.chart.dayLabel', {
    date: dateText,
    done: d.done_count,
    total: d.due_count,
  })
}

const activeDay = computed(() => {
  const target = activeDate.value || props.today
  return props.days.find((d) => d.date === target) ?? props.days.at(-1) ?? null
})

function barStyle(d: CalendarDay, idx: number) {
  const r = ratioOf(d)
  const heightPct = d.due_count <= 0 ? 14 : Math.max(18, Math.round(r * 100))
  return {
    height: `${heightPct}%`,
    '--bar-delay': `${idx * 24}ms`,
  }
}

function shortDay(d: CalendarDay): string {
  return weekdayName(d.weekday, 'narrow')
}
</script>

<template>
  <section
    class="card card-border bg-base-100/90 border-base-300/80 p-4 sm:p-5 shadow-xs"
    data-testid="momentum-chart"
  >
    <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
      <div class="flex items-center gap-2">
        <Icon icon="lucide:trending-up" class="size-4 text-primary" aria-hidden="true" />
        <h2 class="text-sm font-semibold text-base-content">{{ t('checkin.chart.title') }}</h2>
      </div>
      <span
        v-if="activeDay"
        class="text-xs font-medium text-base-content/70 tabular-nums"
        data-testid="momentum-caption"
      >
        {{ dayAriaLabel(activeDay) }}
      </span>
    </div>

    <div
      v-if="loading && days.length === 0"
      class="h-24 flex items-center justify-center"
      aria-busy="true"
    >
      <span class="loading loading-dots loading-sm text-primary" aria-hidden="true"></span>
    </div>

    <div
      v-else-if="days.length > 0"
      class="grid grid-cols-14 gap-1.5 sm:gap-2 items-end h-24 pt-2"
      role="group"
      :aria-label="t('checkin.chart.title')"
    >
      <button
        v-for="(d, idx) in days"
        :key="d.date"
        type="button"
        class="group flex flex-col items-center justify-end h-full gap-1.5 focus-visible:outline-none"
        :aria-label="dayAriaLabel(d)"
        :data-date="d.date"
        :data-state="stateOf(d)"
        @mouseenter="activeDate = d.date"
        @mouseleave="activeDate = null"
        @focus="activeDate = d.date"
        @blur="activeDate = null"
      >
        <span class="relative flex-1 w-full flex items-end justify-center">
          <span
            class="momentum-bar w-full max-w-5 rounded-t-md transition-colors duration-200 group-focus-visible:ring-2 group-focus-visible:ring-primary"
            :class="[
              stateOf(d) === 'done'
                ? 'bg-success'
                : stateOf(d) === 'partial'
                  ? 'bg-primary'
                  : stateOf(d) === 'off'
                    ? 'bg-base-300/50'
                    : 'bg-base-300',
              d.date === today ? 'ring-2 ring-primary/50 ring-offset-1 ring-offset-base-100' : '',
            ]"
            :style="barStyle(d, idx)"
          ></span>
        </span>
        <span
          class="text-[10px] leading-none font-medium tabular-nums"
          :class="d.date === today ? 'text-primary font-bold' : 'text-base-content/55'"
          aria-hidden="true"
        >
          {{ shortDay(d) }}
        </span>
      </button>
    </div>

    <div class="mt-3 flex items-center justify-end gap-3 text-[11px] text-base-content/60">
      <span class="inline-flex items-center gap-1">
        <span class="size-2 rounded-xs bg-base-300 inline-block" aria-hidden="true"></span>
        {{ t('checkin.chart.legendLess') }}
      </span>
      <span class="inline-flex items-center gap-1">
        <span class="size-2 rounded-xs bg-primary inline-block" aria-hidden="true"></span>
        {{ t('checkin.chart.legendPartial') }}
      </span>
      <span class="inline-flex items-center gap-1">
        <span class="size-2 rounded-xs bg-success inline-block" aria-hidden="true"></span>
        {{ t('checkin.chart.legendDone') }}
      </span>
    </div>
  </section>
</template>

<style scoped>
.grid-cols-14 {
  grid-template-columns: repeat(14, minmax(0, 1fr));
}

.momentum-bar {
  transform-origin: bottom;
}

@media (prefers-reduced-motion: no-preference) {
  .momentum-bar {
    animation: momentum-grow 0.45s cubic-bezier(0.22, 1, 0.36, 1) backwards;
    animation-delay: var(--bar-delay, 0ms);
  }
}

@keyframes momentum-grow {
  from {
    transform: scaleY(0.08);
    opacity: 0.4;
  }
  to {
    transform: scaleY(1);
    opacity: 1;
  }
}
</style>
