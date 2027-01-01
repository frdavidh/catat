import { createApp } from 'vue'
import App from './App.vue'
import { handlers, session, state } from './client.js'
import { completeOAuth } from './lib/callback.js'
import { createAppRouter } from './router.js'
import './style.css'

// Harus sebelum router dibuat: token di fragment dibaca lalu URL dibersihkan,
// sehingga tidak tertinggal di riwayat browser.
if (window.location.pathname === '/auth/callback') {
  const result = completeOAuth(session, window.location)
  if (!result.ok) state.notice = result.message
  window.history.replaceState(null, '', result.ok ? '/' : '/masuk')
}

const router = createAppRouter()

handlers.unauthorized = () => {
  state.session = null
  state.notice = 'Sesi berakhir. Silakan masuk lagi.'
  router.replace({ name: 'login' })
}

createApp(App).use(router).mount('#app')
