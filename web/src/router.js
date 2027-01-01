import { createRouter, createWebHistory } from 'vue-router'
import { session, state } from './client.js'
import CategoriesView from './views/CategoriesView.vue'
import DashboardView from './views/DashboardView.vue'
import LoginView from './views/LoginView.vue'
import TransactionsView from './views/TransactionsView.vue'

const routes = [
  { path: '/', name: 'dashboard', component: DashboardView, meta: { auth: true, title: 'Dashboard' } },
  { path: '/transaksi', name: 'transactions', component: TransactionsView, meta: { auth: true, title: 'Transaksi' } },
  { path: '/kategori', name: 'categories', component: CategoriesView, meta: { auth: true, title: 'Kategori' } },
  { path: '/masuk', name: 'login', component: LoginView, meta: { title: 'Masuk' } },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

// Dibuat lewat fungsi agar main.js sempat membersihkan URL callback lebih dulu.
export function createAppRouter() {
  const router = createRouter({ history: createWebHistory(), routes })

  router.beforeEach((to) => {
    const current = session.current()
    if (to.meta.auth && !current) return { name: 'login' }
    if (to.name === 'login' && current) return { name: 'dashboard' }
  })

  router.afterEach((to, from, failure) => {
    // Navigasi yang batal (misalnya duplikat) tidak boleh menghapus pesan.
    if (failure) return
    state.session = session.current()
    if (from.name === 'login') state.notice = ''
    document.title = `${to.meta.title} - Catat`
  })

  return router
}
