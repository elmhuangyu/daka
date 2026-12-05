import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'
import CheckinView from './CheckinView.vue'
import { makeRouter } from '../router'
import { setHomePage, syncHomePageFromStorage } from '../composables/homePage'
import { usePrivacyStore } from '../stores/privacy'

function jsonRes(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const sampleToday = {
  date: '2026-12-05',
  weekday: 6,
  timezone: 'UTC',
  progress: { done: 1, total: 2 },
  items: [
    {
      id: 1,
      name: 'Morning Run',
      category_id: null,
      tracker_type: 'boolean',
      kind: 'ongoing',
      is_sensitive: false,
      due: true,
      done: true,
      log_ids: [10],
    },
    {
      id: 2,
      name: 'Read 20 pages',
      category_id: null,
      tracker_type: 'boolean',
      kind: 'ongoing',
      is_sensitive: false,
      due: true,
      done: false,
      log_ids: [],
    },
  ],
}

const sampleItems = {
  items: [
    {
      id: 1,
      name: 'Morning Run',
      emoji: '🏃',
      tracker_type: 'boolean',
      kind: 'ongoing',
      polarity: 'positive',
      category_id: null,
      effective_sensitive: false,
      options: [],
      current_rule: { schedule_type: 'fixed_rrule' },
    },
    {
      id: 2,
      name: 'Read 20 pages',
      emoji: '📖',
      tracker_type: 'boolean',
      kind: 'ongoing',
      polarity: 'positive',
      category_id: null,
      effective_sensitive: false,
      options: [],
      current_rule: { schedule_type: 'fixed_rrule' },
    },
  ],
}

const sampleCalendar = {
  start: '2026-11-22',
  end: '2026-12-05',
  timezone: 'UTC',
  today: '2026-12-05',
  week_start: 1,
  holiday_region: '',
  holiday_published: false,
  freezes: [],
  days: [
    {
      date: '2026-12-03',
      weekday: 4,
      day_type: 'normal',
      is_off_day: false,
      makeup_workday: false,
      frozen: false,
      status: 'all_done',
      due_count: 2,
      done_count: 2,
      partial_count: 0,
      has_overdue: false,
      items: [],
    },
    {
      date: '2026-12-04',
      weekday: 5,
      day_type: 'normal',
      is_off_day: false,
      makeup_workday: false,
      frozen: false,
      status: 'all_done',
      due_count: 2,
      done_count: 2,
      partial_count: 0,
      has_overdue: false,
      items: [],
    },
    {
      date: '2026-12-05',
      weekday: 6,
      day_type: 'normal',
      is_off_day: false,
      makeup_workday: false,
      frozen: false,
      status: 'partial',
      due_count: 2,
      done_count: 1,
      partial_count: 0,
      has_overdue: false,
      items: [],
    },
  ],
}

let fetchMock: ReturnType<typeof vi.fn>

beforeEach(() => {
  localStorage.clear()
  syncHomePageFromStorage()
  fetchMock = vi.fn<(url: string, init?: RequestInit) => Promise<Response>>(
    async (url: string, init?: RequestInit) => {
      if (url === '/api/auth/status') {
        return jsonRes({ oidc_enabled: false, login_required: false, authenticated: true })
      }
      if (url.startsWith('/api/view/today')) return jsonRes(sampleToday)
      if (url.startsWith('/api/items')) return jsonRes(sampleItems)
      if (url.startsWith('/api/categories')) return jsonRes({ categories: [] })
      if (url.startsWith('/api/checkins?'))
        return jsonRes([
          { id: 10, item_id: 1, option_id: null, date: '2026-12-05', value: 1, note: '' },
        ])
      if (url.startsWith('/api/view/calendar')) return jsonRes(sampleCalendar)
      if (url === '/api/checkins' && init?.method === 'POST') return jsonRes({ id: 11 })
      return jsonRes({})
    },
  )
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  setHomePage('today')
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('CheckinView', () => {
  it('renders progress ring, streak, momentum chart, and toggles check-in', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = makeRouter(createMemoryHistory())
    await router.push('/checkin')
    await router.isReady()

    const w = mount(CheckinView, { global: { plugins: [pinia, router] } })
    await flushPromises()

    expect(w.get('[data-testid=checkin-progress]').attributes('value')).toBe('50')
    expect(w.get('[data-testid=checkin-progress-count]').text()).toBe('1 / 2')
    expect(w.get('[data-testid=checkin-streak]').text()).toContain('2d streak')
    expect(w.get('[data-testid=momentum-chart]').findAll('button')).toHaveLength(3)

    await w.get('[data-testid=checkin-toggle-2]').trigger('click')
    await flushPromises()

    const postCalls = fetchMock.mock.calls.filter(
      (c) => String(c[0]) === '/api/checkins' && c[1]?.method === 'POST',
    )
    expect(postCalls).toHaveLength(1)
    w.unmount()
  })

  it('redacts momentum chart labels when privacy guard is enabled', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = makeRouter(createMemoryHistory())
    await router.push('/checkin')
    await router.isReady()

    const w = mount(CheckinView, { global: { plugins: [pinia, router] } })
    await flushPromises()

    const privacy = usePrivacyStore()
    privacy.set(true)
    await flushPromises()

    const caption = w.get('[data-testid=momentum-caption]').text()
    expect(caption).toContain('activity hidden')
    expect(caption).not.toContain('1 of 2')
    w.unmount()
  })

  it('redirects / to /checkin when home page preference is checkin', async () => {
    setHomePage('checkin')
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = makeRouter(createMemoryHistory())
    await router.push('/')
    await router.isReady()
    expect(router.currentRoute.value.name).toBe('checkin')

    await router.push('/today')
    expect(router.currentRoute.value.name).toBe('today-page')
  })
})
