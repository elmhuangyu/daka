import { createRouter, createWebHistory, type RouterHistory } from 'vue-router'
import { useAuthStore } from './stores/auth'
import { currentHomePage } from './composables/homePage'

declare module 'vue-router' {
  interface RouteMeta {
    /** Reachable without a session; rendered without the app layout. */
    public?: boolean
    title?: string
  }
}

// meta.title is only read by PlaceholderView, which no route uses at the moment, so these
// literals are not translated.
export function makeRouter(history: RouterHistory = createWebHistory()) {
  const router = createRouter({
    history,
    routes: [
      {
        path: '/login',
        name: 'login',
        component: () => import('./views/LoginView.vue'),
        meta: { public: true },
      },
      {
        path: '/',
        name: 'today',
        component: () => import('./views/TodayView.vue'),
        meta: { title: 'Today' },
      },
      {
        path: '/today',
        name: 'today-page',
        component: () => import('./views/TodayView.vue'),
        meta: { title: 'Today' },
      },
      {
        path: '/checkin',
        name: 'checkin',
        component: () => import('./views/CheckinView.vue'),
        meta: { title: 'Check-in' },
      },
      {
        path: '/calendar',
        name: 'calendar',
        component: () => import('./views/CalendarView.vue'),
        meta: { title: 'Calendar' },
      },
      {
        path: '/projects',
        name: 'projects',
        component: () => import('./views/ProjectsView.vue'),
        meta: { title: 'Projects' },
      },
      {
        path: '/projects/:id(\\d+)',
        name: 'project-detail',
        component: () => import('./views/ProjectDetailView.vue'),
        meta: { title: 'Project' },
      },
      {
        path: '/items',
        component: () => import('./views/ItemsView.vue'),
        meta: { title: 'Items' },
        children: [
          {
            path: '',
            name: 'items',
            component: () => import('./views/ItemsEmpty.vue'),
            meta: { title: 'Items' },
          },
          {
            path: ':id(\\d+)',
            name: 'item-detail',
            component: () => import('./views/ItemDetailView.vue'),
            meta: { title: 'Item' },
          },
        ],
      },
      {
        path: '/items/new',
        name: 'item-new',
        component: () => import('./views/ItemEditorView.vue'),
        meta: { title: 'New item' },
      },
      {
        path: '/items/:id(\\d+)/edit',
        name: 'item-edit',
        component: () => import('./views/ItemEditorView.vue'),
        meta: { title: 'Edit item' },
      },
      {
        path: '/settings',
        name: 'settings',
        component: () => import('./views/SettingsView.vue'),
        meta: { title: 'Settings' },
      },
      { path: '/:pathMatch(.*)*', redirect: '/' },
    ],
  })
  router.beforeEach(async (to) => {
    const auth = useAuthStore()
    await auth.init()
    const needsLogin = auth.loginRequired && !auth.authenticated
    if (needsLogin && !to.meta.public) return { name: 'login' }
    if (!needsLogin && to.name === 'login') {
      return { name: currentHomePage() === 'checkin' ? 'checkin' : 'today' }
    }
    if (!needsLogin && to.path === '/' && currentHomePage() === 'checkin') {
      return { name: 'checkin' }
    }
  })
  return router
}
