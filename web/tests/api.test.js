import assert from 'node:assert/strict'
import { test } from 'node:test'
import { ApiError, createApi } from '../src/lib/api.js'

function setup({ status = 200, body = {}, token = 'abc', fetchError } = {}) {
  const calls = []
  const expired = []
  let unauthorized = 0
  const api = createApi({
    baseUrl: 'http://api.test/',
    session: { token: () => token, expire: (value) => expired.push(value) },
    fetch: async (url, options) => {
      calls.push({ url, ...options })
      if (fetchError) throw fetchError
      return { ok: status < 300, status, json: async () => body }
    },
    onUnauthorized: () => unauthorized++,
  })
  return { api, calls, expired, unauthorizedCount: () => unauthorized }
}

test('login Google memakai credentials include tanpa Authorization', async () => {
  const { api, calls } = setup()
  await api.googleLogin()
  assert.equal(calls[0].url, 'http://api.test/users/google/login')
  assert.equal(calls[0].credentials, 'include')
  assert.equal(calls[0].headers.Authorization, undefined)
})

test('permintaan lain mengirim Bearer token', async () => {
  const { api, calls } = setup()
  await api.transactions(2, 10)
  assert.equal(calls[0].url, 'http://api.test/transaction?page_id=2&page_size=10')
  assert.equal(calls[0].headers.Authorization, 'Bearer abc')
  assert.equal(calls[0].credentials, undefined)
})

test('daftar bernilai null menjadi array kosong', async () => {
  const { api } = setup({ body: null })
  assert.deepEqual(await api.categories('EXPENSE'), [])
  assert.deepEqual(await api.transactions(1, 10), [])
  assert.deepEqual(await api.expensesByCategory({}), [])
  assert.deepEqual(await api.dailyTrend({}), [])
})

test('401 membuang token dan mengeluarkan user', async () => {
  const { api, expired, unauthorizedCount } = setup({ status: 401, body: { error: 'x' } })
  await assert.rejects(api.balance(), { status: 401 })
  assert.deepEqual(expired, ['abc'])
  assert.equal(unauthorizedCount(), 1)
})

test('tanpa token, permintaan tidak dikirim', async () => {
  const { api, calls, unauthorizedCount } = setup({ token: null })
  await assert.rejects(api.balance(), ApiError)
  assert.equal(calls.length, 0)
  assert.equal(unauthorizedCount(), 1)
})

test('404 pada endpoint demo diteruskan sebagai status, bukan keluar', async () => {
  const { api, unauthorizedCount } = setup({ status: 404, body: null })
  await assert.rejects(api.createDemo(), { status: 404 })
  assert.equal(unauthorizedCount(), 0)
})

test('pesan error berbahasa Indonesia', async () => {
  const limited = setup({ status: 429, body: { error: 'rate limit exceeded', retry_after: 7 } })
  await assert.rejects(limited.api.balance(), /Coba lagi dalam 7 detik/)

  const full = setup({ status: 503, body: { error: 'akun demo sedang penuh, coba lagi nanti' } })
  await assert.rejects(full.api.createDemo(), /^ApiError: Akun demo sedang penuh/)

  const server = setup({ status: 500, body: { error: 'pq: secret detail' } })
  await assert.rejects(server.api.balance(), /Terjadi kesalahan di server/)

  const offline = setup({ fetchError: new TypeError('Failed to fetch') })
  await assert.rejects(offline.api.balance(), /Tidak dapat menghubungi server/)
})
