import { reactive } from 'vue'
import { createApi } from './lib/api.js'
import { browserTimeZone } from './lib/format.js'
import { createSession } from './lib/session.js'

export const session = createSession({
  storage: window.localStorage,
  tabStorage: window.sessionStorage,
})

// state.session disalin dari penyimpanan setiap pindah halaman. version dinaikkan
// setiap data berubah, agar halaman yang sedang tampil memuat ulang.
export const state = reactive({
  session: null,
  notice: '',
  callbackError: '',
  user: null,
  adding: false,
  version: 0,
})

// Diisi di main.js, setelah router dibuat.
export const handlers = { unauthorized() {} }

export const api = createApi({
  baseUrl: import.meta.env.VITE_API_URL || 'http://localhost:3000',
  session,
  fetch: (...args) => window.fetch(...args),
  onUnauthorized: () => handlers.unauthorized(),
  timeZone: browserTimeZone,
})

let userToken = null

// Profil diambil sekali per token.
export async function loadUser() {
  const token = session.token()
  if (state.user && userToken === token) return state.user
  const user = await api.user()
  userToken = token
  state.user = user
  return user
}

export function clearUser() {
  userToken = null
  state.user = null
  state.adding = false
}

export function logout() {
  session.logout()
  clearUser()
  state.notice = ''
}
