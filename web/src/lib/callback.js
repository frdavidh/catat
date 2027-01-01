// Pesan yang dikirim backend lewat ?error=. Teks lain dari URL tidak ditampilkan,
// supaya tautan buatan orang lain tidak bisa menaruh pesan sembarangan.
const KNOWN_ERRORS = new Set([
  'Sesi login tidak valid, silakan coba lagi',
  'Kode autentikasi tidak ditemukan',
  'Gagal memverifikasi dengan Google',
  'Gagal mengambil data dari Google',
  'Gagal membaca data user',
  'Gagal memproses data user',
  'Data akun Google tidak lengkap',
  'Email sudah terdaftar',
  'Gagal membuat akun',
  'Gagal mengambil data akun',
  'Gagal membuat sesi',
])

const GENERIC_ERROR = 'Login Google gagal, silakan coba lagi.'

// completeOAuth memproses /auth/callback. Token hanya diterima bila tab ini yang
// memulai login, agar tautan berisi token orang lain tidak bisa dipakai.
export function completeOAuth(session, { hash, search }) {
  const pending = session.consumeOAuth()
  const token = new URLSearchParams(hash.replace(/^#/, '')).get('access_token')
  const error = new URLSearchParams(search).get('error')

  if (error) return { ok: false, message: KNOWN_ERRORS.has(error) ? error : GENERIC_ERROR }
  if (!pending) return { ok: false, message: 'Sesi login tidak ditemukan. Mulai lagi dari halaman ini.' }
  if (!token || !session.loginWithToken(token)) return { ok: false, message: GENERIC_ERROR }
  return { ok: true }
}
