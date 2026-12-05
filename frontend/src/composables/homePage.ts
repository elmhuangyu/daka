import { ref } from 'vue'

export type HomePage = 'today' | 'checkin'

export const HOME_PAGE_STORAGE_KEY = 'daka:home_page'

function readSavedHomePage(): HomePage {
  try {
    if (typeof localStorage !== 'undefined') {
      const saved = localStorage.getItem(HOME_PAGE_STORAGE_KEY)
      if (saved === 'checkin' || saved === 'today') {
        return saved
      }
    }
  } catch {
    // localStorage may be unavailable or restricted
  }
  return 'today'
}

export const activeHomePage = ref<HomePage>(readSavedHomePage())

export function currentHomePage(): HomePage {
  return activeHomePage.value
}

export function setHomePage(page: HomePage): void {
  activeHomePage.value = page
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(HOME_PAGE_STORAGE_KEY, page)
    }
  } catch {
    // localStorage may be unavailable or restricted
  }
}

/** Reset reactive state from localStorage (useful for tests). */
export function syncHomePageFromStorage(): void {
  activeHomePage.value = readSavedHomePage()
}
