<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { Icon } from '@iconify/vue'
import { getCalendarView, type CalendarDay, type CheckinInput } from '../api'
import { celebrate, celebrateAll, trackPointer } from '../composables/useCelebration'
import { useOfflineStore } from '../stores/offline'
import { usePrivacyStore } from '../stores/privacy'
import { useTodayStore } from '../stores/today'
import { fmt, quotaText, valueRows, type CardVM, type ValueRow } from '../today/logic'
import { formatCustomDate, weekdayName } from '../i18n/format'
import { useI18n } from '../i18n'
import CheckinProgressRing from '../components/checkin/CheckinProgressRing.vue'
import MomentumChart from '../components/checkin/MomentumChart.vue'
import CategoryFilter from '../components/today/CategoryFilter.vue'

const { t } = useI18n()
const store = useTodayStore()
const privacy = usePrivacyStore()
const offline = useOfflineStore()

const hideCompleted = ref(false)
const momentumDays = ref<CalendarDay[]>([])
const momentumLoading = ref(false)
let momentumSeq = 0

function offsetDate(dateStr: string, days: number): string {
  const [y, m, d] = dateStr.split('-').map(Number)
  const dt = new Date(Date.UTC(y!, m! - 1, d! + days))
  return dt.toISOString().slice(0, 10)
}

async function loadMomentum(todayStr: string) {
  const my = ++momentumSeq
  const redact = privacy.redact
  momentumLoading.value = true
  try {
    const start = offsetDate(todayStr, -13)
    const data = await getCalendarView(start, todayStr, redact)
    if (my !== momentumSeq) return
    momentumDays.value = data.days ?? []
  } catch {
    // Momentum chart is supplementary; keep existing or empty state silently.
  } finally {
    if (my === momentumSeq) momentumLoading.value = false
  }
}

watch(
  () => privacy.redact,
  (on) => {
    if (on) {
      momentumSeq++
      momentumDays.value = []
      momentumLoading.value = false
    }
  },
  { flush: 'sync' },
)

watch(
  () => privacy.redact,
  () => {
    void store.refresh()
  },
)

watch(
  () => [store.view?.date, store.logs.length] as const,
  ([date]) => {
    if (date) void loadMomentum(date)
  },
)

onMounted(() => {
  trackPointer()
  void store.refresh()
})

const doneCount = computed(() => store.ring.done + store.todoRing.done)
const totalCount = computed(() => store.ring.total + store.todoRing.total)
const pct = computed(() =>
  totalCount.value > 0 ? Math.min(100, Math.round((doneCount.value / totalCount.value) * 100)) : 0,
)
const remainingCount = computed(() => Math.max(0, totalCount.value - doneCount.value))

const encouragement = computed(() => {
  if (totalCount.value === 0) return t('checkin.encourage.empty')
  if (pct.value >= 100) return t('checkin.encourage.allDone')
  if (pct.value >= 75) return t('checkin.encourage.high')
  if (pct.value >= 40) return t('checkin.encourage.mid')
  if (doneCount.value > 0) return t('checkin.encourage.low')
  return t('checkin.encourage.start')
})

const streakCount = computed(() => {
  const days = momentumDays.value
  if (days.length === 0) return 0
  let streak = 0
  for (let i = days.length - 1; i >= 0; i--) {
    const d = days[i]!
    const isTodayCell = i === days.length - 1
    if (d.due_count <= 0) {
      // Off-days or frozen days don't break the streak.
      continue
    }
    if (d.done_count >= d.due_count || d.frozen) {
      streak++
    } else if (isTodayCell) {
      // Today is still in progress: keep streak from yesterday.
      continue
    } else {
      break
    }
  }
  return streak
})

const rate14 = computed(() => {
  let done = 0
  let due = 0
  for (const d of momentumDays.value) {
    done += d.done_count
    due += d.due_count
  }
  return due > 0 ? Math.round((done / due) * 100) : 0
})

const dueCards = computed<CardVM[]>(() => [...store.overdueCards, ...store.todoCards])

const visibleCards = computed<CardVM[]>(() =>
  hideCompleted.value ? dueCards.value.filter((c) => !c.today?.done) : dueCards.value,
)

const isPending = (itemId: number) => offline.pendingItems.includes(itemId)

function allFinished(): boolean {
  return totalCount.value > 0 && doneCount.value >= totalCount.value
}

async function submitAndCelebrate(input: CheckinInput) {
  const wasFinished = allFinished()
  const wasAdding =
    input.mode === 'set' ||
    input.mode === 'append' ||
    (input.mode === 'delta' && (input.value ?? 0) > 0)
  await store.submit(input)
  if (wasAdding && !store.error) {
    if (!wasFinished && allFinished()) celebrateAll()
    else celebrate()
  }
}

function isToggle(card: CardVM): boolean {
  const d = card.detail
  return (
    (d.tracker_type === 'boolean' && d.polarity !== 'negative') || d.tracker_type === 'maintenance'
  )
}

function isChecked(card: CardVM): boolean {
  return Boolean(card.today?.done) || card.logs.length > 0
}

function toggleCard(card: CardVM) {
  if (store.busy.includes(card.detail.id)) return
  void submitAndCelebrate({
    item_id: card.detail.id,
    mode: isChecked(card) ? 'unset' : 'set',
  })
}

function bumpRow(card: CardVM, row: ValueRow, sign: 1 | -1) {
  if (store.busy.includes(card.detail.id)) return
  const amount = sign === 1 ? row.step : Math.min(row.step, row.current ?? 0)
  if (amount <= 0) return
  void submitAndCelebrate({
    item_id: card.detail.id,
    mode: 'delta',
    value: sign * amount,
    ...(row.optionId != null ? { option_id: row.optionId } : {}),
  })
}

function rowProgress(row: ValueRow): number {
  if (!row.target || row.target <= 0) return 0
  return Math.min(100, Math.round(((row.current ?? 0) / row.target) * 100))
}

function categoryOf(id: number | null) {
  return id != null ? (store.categories.find((c) => c.id === id) ?? null) : null
}
</script>

<template>
  <div class="mx-auto max-w-3xl px-4 py-5 sm:px-6 sm:py-7 space-y-5">
    <!-- Top bar: date + link to full Today view -->
    <header class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-2xl font-bold tracking-tight text-base-content">
          {{ t('checkin.title') }}
        </h1>
        <p v-if="store.view" class="text-sm text-base-content/65 font-medium tabular-nums">
          <span>{{ formatCustomDate(store.view.date) }}</span>
          <span aria-hidden="true"> · </span>
          <span>{{ weekdayName(store.view.weekday) }}</span>
        </p>
      </div>
      <RouterLink
        to="/today"
        class="btn btn-ghost btn-sm gap-1.5 text-base-content/75 hover:text-base-content"
        data-testid="checkin-to-today"
      >
        <span>{{ t('checkin.fullToday') }}</span>
        <Icon icon="lucide:arrow-right" class="size-4" aria-hidden="true" />
      </RouterLink>
    </header>

    <div v-if="store.error" class="alert alert-error text-sm py-2.5" role="alert">
      <span>{{ store.error }}</span>
      <button type="button" class="btn btn-ghost btn-xs" @click="store.refresh()">
        {{ t('common.retry') }}
      </button>
    </div>

    <!-- Hero Progress & Encouragement Card -->
    <section
      class="card card-border bg-base-100/90 border-base-300/80 p-5 sm:p-6 shadow-xs"
      data-testid="checkin-hero"
    >
      <div class="flex flex-col sm:flex-row items-center gap-5 sm:gap-6">
        <CheckinProgressRing :done="doneCount" :total="totalCount" />

        <div class="flex-1 min-w-0 text-center sm:text-left space-y-3">
          <p
            class="text-base sm:text-lg font-semibold text-base-content leading-snug"
            data-testid="checkin-encouragement"
          >
            {{ encouragement }}
          </p>

          <div class="flex flex-wrap items-center justify-center sm:justify-start gap-2">
            <span
              class="inline-flex items-center gap-1.5 rounded-full bg-warning/15 text-warning px-3 py-1 text-xs font-semibold tabular-nums"
              data-testid="checkin-streak"
            >
              <Icon icon="lucide:flame" class="size-3.5" aria-hidden="true" />
              {{ t('checkin.stats.streak', { count: streakCount }) }}
            </span>
            <span
              v-if="momentumDays.length > 0"
              class="inline-flex items-center gap-1.5 rounded-full bg-primary/12 text-primary px-3 py-1 text-xs font-semibold tabular-nums"
              data-testid="checkin-rate14"
            >
              {{ t('checkin.stats.rate14', { pct: rate14 }) }}
            </span>
            <span
              class="inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-semibold tabular-nums"
              :class="
                remainingCount === 0 && totalCount > 0
                  ? 'bg-success/15 text-success'
                  : 'bg-base-200 text-base-content/75'
              "
            >
              {{
                remainingCount === 0 && totalCount > 0
                  ? t('checkin.stats.allClear')
                  : t('checkin.stats.remaining', { count: remainingCount })
              }}
            </span>
          </div>
        </div>
      </div>
    </section>

    <!-- 14-day Momentum Bar Chart -->
    <MomentumChart
      :days="momentumDays"
      :today="store.view?.date ?? ''"
      :redact="privacy.redact"
      :loading="momentumLoading"
    />

    <!-- Category filter + Hide completed toggle -->
    <div
      v-if="store.categories.length > 0 || dueCards.some((c) => c.today?.done)"
      class="flex flex-wrap items-center justify-between gap-3"
    >
      <CategoryFilter
        v-if="store.categories.length > 0"
        v-model="store.filter"
        :categories="store.categories"
        :counts="store.categoryCounts.counts"
        :total="store.categoryCounts.total"
      />
      <button
        v-if="dueCards.some((c) => c.today?.done)"
        type="button"
        class="btn btn-ghost btn-xs ml-auto text-base-content/70"
        data-testid="toggle-hide-completed"
        @click="hideCompleted = !hideCompleted"
      >
        {{ hideCompleted ? t('checkin.showCompleted') : t('checkin.hideCompleted') }}
      </button>
    </div>

    <!-- Loading skeleton -->
    <div v-if="store.loading && !store.view" class="space-y-3" aria-busy="true">
      <div v-for="i in 3" :key="i" class="skeleton h-16 w-full rounded-2xl"></div>
    </div>

    <!-- Due check-in list -->
    <section v-else-if="visibleCards.length > 0" class="space-y-2.5" data-testid="checkin-list">
      <div
        v-for="card in visibleCards"
        :key="card.detail.id"
        class="checkin-item group rounded-2xl border transition-all duration-200"
        :class="[
          isChecked(card)
            ? 'bg-base-200/45 border-base-300/60 opacity-80'
            : 'bg-base-100 border-base-300/90 shadow-2xs hover:border-primary/40 hover:shadow-sm',
        ]"
        :data-testid="`checkin-card-${card.detail.id}`"
      >
        <!-- Boolean / Maintenance / Event toggle row -->
        <div v-if="isToggle(card)" class="flex items-center gap-3.5 p-3.5 sm:p-4">
          <button
            type="button"
            class="checkin-btn flex size-10 shrink-0 items-center justify-center rounded-xl border-2 transition-all duration-200 active:scale-90 cursor-pointer"
            :class="
              isChecked(card)
                ? 'bg-success border-success text-success-content shadow-xs'
                : 'border-base-300 bg-base-100 text-transparent hover:border-primary hover:bg-primary/8'
            "
            :disabled="store.busy.includes(card.detail.id)"
            :aria-pressed="isChecked(card)"
            :aria-label="card.detail.name"
            :data-testid="`checkin-toggle-${card.detail.id}`"
            @click="toggleCard(card)"
          >
            <Icon
              icon="lucide:check"
              class="size-5 transition-transform duration-200"
              :class="isChecked(card) ? 'scale-100' : 'scale-50 opacity-0'"
              aria-hidden="true"
            />
          </button>

          <button
            type="button"
            class="flex-1 min-w-0 text-left cursor-pointer"
            :disabled="store.busy.includes(card.detail.id)"
            @click="toggleCard(card)"
          >
            <div class="flex items-center gap-2">
              <span v-if="card.detail.emoji" class="text-lg leading-none" aria-hidden="true">
                {{ card.detail.emoji }}
              </span>
              <span
                class="name font-semibold text-sm sm:text-base truncate"
                :class="[
                  { sensitive: card.detail.effective_sensitive },
                  isChecked(card) ? 'line-through text-base-content/55' : 'text-base-content',
                ]"
              >
                {{ card.detail.name }}
              </span>
              <span
                v-if="card.today?.overdue && !card.today?.done"
                class="badge badge-warning badge-xs font-medium shrink-0"
              >
                {{ t('checkin.overdueBadge') }}
              </span>
              <span v-if="isPending(card.detail.id)" class="badge badge-ghost badge-xs shrink-0">
                …
              </span>
            </div>
            <p
              v-if="categoryOf(card.detail.category_id)"
              class="mt-0.5 text-xs text-base-content/55 truncate"
            >
              {{ categoryOf(card.detail.category_id)?.name }}
            </p>
          </button>

          <span v-if="isChecked(card)" class="badge badge-success badge-sm font-medium shrink-0">
            {{ t('checkin.doneBadge') }}
          </span>
        </div>

        <!-- Counter / Metric row -->
        <div v-else class="p-3.5 sm:p-4 space-y-2.5">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <span v-if="card.detail.emoji" class="text-lg leading-none" aria-hidden="true">
                {{ card.detail.emoji }}
              </span>
              <span
                class="name font-semibold text-sm sm:text-base truncate"
                :class="{ sensitive: card.detail.effective_sensitive }"
              >
                {{ card.detail.name }}
              </span>
            </div>
            <span v-if="card.today?.done" class="badge badge-success badge-sm font-medium shrink-0">
              {{ t('checkin.doneBadge') }}
            </span>
          </div>

          <div v-for="row in valueRows(card.detail, card.logs)" :key="row.key" class="space-y-1.5">
            <div class="flex items-center justify-between gap-3">
              <span class="text-xs text-base-content/70 truncate">
                <template v-if="row.label">{{ row.label }} · </template>
                <span class="font-semibold text-base-content tabular-nums">
                  {{ fmt(row.current ?? 0) }}
                </span>
                <template v-if="row.target != null"> / {{ fmt(row.target) }} </template>
                <template v-if="row.unit"> {{ row.unit }}</template>
              </span>

              <div class="flex items-center gap-1.5 shrink-0">
                <button
                  type="button"
                  class="btn btn-circle btn-xs btn-ghost border border-base-300"
                  :disabled="store.busy.includes(card.detail.id) || (row.current ?? 0) <= 0"
                  :aria-label="t('today.card.decrease')"
                  :data-testid="`checkin-dec-${card.detail.id}`"
                  @click="bumpRow(card, row, -1)"
                >
                  <Icon icon="lucide:minus" class="size-3.5" aria-hidden="true" />
                </button>
                <button
                  type="button"
                  class="btn btn-circle btn-xs btn-primary"
                  :disabled="store.busy.includes(card.detail.id)"
                  :aria-label="t('today.card.increase')"
                  :data-testid="`checkin-inc-${card.detail.id}`"
                  @click="bumpRow(card, row, 1)"
                >
                  <Icon icon="lucide:plus" class="size-3.5" aria-hidden="true" />
                </button>
              </div>
            </div>

            <div
              v-if="row.target != null && row.target > 0"
              class="h-1.5 w-full rounded-full bg-base-200 overflow-hidden"
            >
              <div
                class="h-full rounded-full transition-all duration-300"
                :class="rowProgress(row) >= 100 ? 'bg-success' : 'bg-primary'"
                :style="{ width: `${rowProgress(row)}%` }"
              ></div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Empty state -->
    <section
      v-else
      class="card card-border bg-base-100/80 border-base-300/80 p-8 text-center space-y-3"
      data-testid="checkin-empty"
    >
      <p class="text-sm text-base-content/70">
        {{ store.filter === 'all' ? t('checkin.empty') : t('checkin.emptyFilter') }}
      </p>
      <div class="flex items-center justify-center gap-2">
        <RouterLink to="/items" class="btn btn-sm btn-primary">
          {{ t('checkin.manageItems') }}
        </RouterLink>
      </div>
    </section>

    <!-- Period Goals (compact) -->
    <section v-if="store.goalCards.length > 0" class="space-y-2.5" data-testid="checkin-goals">
      <h2 class="text-xs font-semibold uppercase tracking-wider text-base-content/55 px-1">
        {{ t('checkin.section.goals') }}
      </h2>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
        <div
          v-for="goal in store.goalCards"
          :key="goal.detail.id"
          class="card card-border bg-base-100/90 border-base-300/80 p-3.5 flex-row items-center justify-between gap-3"
        >
          <div class="min-w-0">
            <div class="flex items-center gap-1.5">
              <span v-if="goal.detail.emoji" class="text-base leading-none" aria-hidden="true">
                {{ goal.detail.emoji }}
              </span>
              <span
                class="name text-sm font-semibold truncate"
                :class="{ sensitive: goal.detail.effective_sensitive }"
              >
                {{ goal.detail.name }}
              </span>
            </div>
            <p class="text-xs text-base-content/60 mt-0.5 truncate">{{ quotaText(goal.detail) }}</p>
          </div>
          <button
            type="button"
            class="btn btn-circle btn-sm btn-primary shrink-0 active:scale-90 transition-transform"
            :disabled="store.busy.includes(goal.detail.id)"
            :aria-label="goal.detail.name"
            :data-testid="`checkin-goal-add-${goal.detail.id}`"
            @click="submitAndCelebrate({ item_id: goal.detail.id, mode: 'append' })"
          >
            <Icon icon="lucide:plus" class="size-4" aria-hidden="true" />
          </button>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.checkin-item {
  transition:
    transform 0.18s ease,
    border-color 0.2s ease,
    background-color 0.2s ease,
    opacity 0.2s ease;
}

@media (prefers-reduced-motion: no-preference) {
  .checkin-btn:active {
    transform: scale(0.9);
  }
}
</style>
