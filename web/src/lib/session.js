// Penyimpanan sesi. Token demo disimpan terpisah agar "Keluar" lalu masuk lagi
// memakai akun demo yang sama sampai kedaluwarsa, bukan membuat akun baru.

export const SESSION_KEY = 'catat.session'
export const DEMO_KEY = 'catat.demo'
export const OAUTH_KEY = 'catat.oauthPending'

// Klaim hanya dibaca untuk tampilan. Tanda tangan diverifikasi server.
function jwtClaims(token) {
  try {
    const payload = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    return JSON.parse(atob(payload)) ?? {}
  } catch {
    return {}
  }
}

// jwtExpiry membaca klaim exp (dalam milidetik).
export function jwtExpiry(token) {
  const { exp } = jwtClaims(token)
  return Number.isFinite(exp) ? exp * 1000 : null
}

// Akun demo bisa hilang sebelum masanya habis bila slot demo penuh.
export const expiredNotice = (session) =>
  session?.demo
    ? 'Akun demo ini sudah berakhir. Buat akun demo baru untuk mencoba lagi.'
    : 'Sesi berakhir. Silakan masuk lagi.'

export const isAdminToken = (token) => String(jwtClaims(token).role).toUpperCase() === 'ADMIN'

export function createSession({ storage, tabStorage, now = () => Date.now() }) {
  function stored(key) {
    try {
      return JSON.parse(storage.getItem(key))
    } catch {
      return null
    }
  }

  // Entri yang rusak atau kedaluwarsa dihapus saat dibaca.
  function read(key) {
    const entry = stored(key)
    if (entry?.token && entry.expiresAt > now()) return entry
    storage.removeItem(key)
    return null
  }

  function write(key, entry) {
    storage.setItem(key, JSON.stringify(entry))
  }

  return {
    current: () => read(SESSION_KEY),
    token: () => read(SESSION_KEY)?.token ?? null,
    cachedDemo: () => read(DEMO_KEY),

    loginWithToken(token) {
      const expiresAt = jwtExpiry(token)
      if (!expiresAt || expiresAt <= now()) return false
      write(SESSION_KEY, { token, expiresAt, demo: false })
      return true
    },

    loginDemo(response) {
      const entry = {
        token: response.access_token,
        expiresAt: Date.parse(response.expires_at),
        demo: true,
      }
      write(DEMO_KEY, entry)
      write(SESSION_KEY, entry)
    },

    resumeDemo() {
      const demo = read(DEMO_KEY)
      if (demo) write(SESSION_KEY, demo)
      return Boolean(demo)
    },

    logout() {
      storage.removeItem(SESSION_KEY)
    },

    // Dipanggil saat server menolak token. Sesi yang lebih baru tidak ikut dibuang.
    expire(token) {
      for (const key of [SESSION_KEY, DEMO_KEY]) {
        if (stored(key)?.token === token) storage.removeItem(key)
      }
    },

    // Penanda bahwa tab ini yang memulai login Google.
    beginOAuth() {
      tabStorage.setItem(OAUTH_KEY, '1')
    },

    consumeOAuth() {
      const pending = tabStorage.getItem(OAUTH_KEY) === '1'
      tabStorage.removeItem(OAUTH_KEY)
      return pending
    },
  }
}
