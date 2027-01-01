import { createApp } from 'vue'
import App from './App.vue'
import { clearUser, handlers, session, state } from './client.js'
import { completeOAuth } from './lib/callback.js'
import { applyTheme, savedTheme } from './lib/theme.js'
import { createAppRouter } from './router.js'
import './style.css'

// Di sini, bukan skrip inline di index.html, karena CSP produksi melarangnya.
applyTheme(savedTheme())

// Harus sebelum router dibuat: token di fragment dibaca lalu URL dibersihkan,
// sehingga tidak tertinggal di riwayat browser.
if (window.location.pathname === '/auth/callback') {
  const result = completeOAuth(session, window.location)
  if (!result.ok) state.callbackError = result.message
  window.history.replaceState(null, '', result.ok ? '/' : '/auth/callback')
}

const router = createAppRouter()

handlers.unauthorized = () => {
  state.session = null
  clearUser()
  state.notice = 'Sesi berakhir. Silakan masuk lagi.'
  router.replace({ name: 'login' })
}

createApp(App).use(router).mount('#app')
