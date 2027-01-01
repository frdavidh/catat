import { createRouter, createWebHistory } from 'vue-router'
import { session, state } from './client.js'
import { isAdminToken } from './lib/session.js'
import AdminDashboardView from './views/AdminDashboardView.vue'
import AdminUsersView from './views/AdminUsersView.vue'
import CallbackView from './views/CallbackView.vue'
import CategoriesView from './views/CategoriesView.vue'
import DashboardView from './views/DashboardView.vue'
import HomeView from './views/HomeView.vue'
import LoginView from './views/LoginView.vue'
import ProfileView from './views/ProfileView.vue'
import TransactionsView from './views/TransactionsView.vue'

const app = (title) => ({ auth: true, nav: true, title })
const admin = (title) => ({ auth: true, admin: true, title })

const routes = [
  { path: '/', name: 'home', component: HomeView, meta: app('Home') },
  { path: '/dashboard', name: 'dashboard', component: DashboardView, meta: app('Dashboard') },
  { path: '/transaksi', name: 'transactions', component: TransactionsView, meta: app('Transaksi') },
  { path: '/kategori', name: 'categories', component: CategoriesView, meta: app('Kategori') },
  { path: '/profil', name: 'profile', component: ProfileView, meta: app('Profil') },
  { path: '/admin', name: 'admin', component: AdminDashboardView, meta: admin('Admin') },
  { path: '/admin/users', name: 'admin-users', component: AdminUsersView, meta: admin('Manajemen Pengguna') },
  { path: '/masuk', name: 'login', component: LoginView, meta: { title: 'Masuk' } },
  { path: '/auth/callback', name: 'callback', component: CallbackView, meta: { title: 'Login Gagal' } },
  // Alamat di frontend lama.
  { path: '/login', redirect: '/masuk' },
  { path: '/transactions', redirect: '/transaksi' },
  { path: '/categories', redirect: '/kategori' },
  { path: '/profile', redirect: '/profil' },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

// Dibuat lewat fungsi agar main.js sempat membersihkan URL callback lebih dulu.
export function createAppRouter() {
  const router = createRouter({
    history: createWebHistory(),
    routes,
    scrollBehavior: () => ({ top: 0 }),
  })

  router.beforeEach((to) => {
    const current = session.current()
    if (to.meta.auth && !current) return { name: 'login' }
    // Hanya penjaga tampilan; server memeriksa role pada setiap request admin.
    if (to.meta.admin && !isAdminToken(current.token)) return { name: 'home' }
    if (to.name === 'login' && current) return { name: 'home' }
    if (to.name === 'callback' && !state.callbackError) return { name: 'login' }
  })

  router.afterEach((to, from, failure) => {
    // Navigasi yang batal (misalnya duplikat) tidak boleh menghapus pesan.
    if (failure) return
    state.session = session.current()
    if (from.name === 'login') state.notice = ''
    if (from.name === 'callback') state.callbackError = ''
    document.title = `${to.meta.title} - Catat`
  })

  return router
}
