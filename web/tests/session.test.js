import assert from 'node:assert/strict'
import { test } from 'node:test'
import { completeOAuth } from '../src/lib/callback.js'
import { createSession, DEMO_KEY, jwtExpiry, SESSION_KEY } from '../src/lib/session.js'
import { fakeJwt, memoryStorage } from './helpers.js'

const START = Date.parse('2027-01-01T00:00:00Z')
const HOUR = 3600_000

function setup() {
  const clock = { now: START }
  const storage = memoryStorage()
  const session = createSession({ storage, tabStorage: memoryStorage(), now: () => clock.now })
  return { session, storage, clock }
}

const demoResponse = { access_token: 'demo-token', expires_at: '2027-01-02T00:00:00Z' }

test('token demo dipakai ulang setelah keluar, sampai expires_at', () => {
  const { session, clock } = setup()
  session.loginDemo(demoResponse)
  session.logout()
  assert.equal(session.token(), null)

  clock.now = START + 23 * HOUR
  assert.equal(session.resumeDemo(), true)
  assert.equal(session.token(), 'demo-token')
  assert.equal(session.current().demo, true)

  clock.now = START + 24 * HOUR
  assert.equal(session.current(), null)
  assert.equal(session.resumeDemo(), false)
})

test('token yang ditolak server dibuang, termasuk cache demo', () => {
  const { session, storage } = setup()
  session.loginDemo(demoResponse)
  session.expire('demo-token')
  assert.equal(storage.getItem(SESSION_KEY), null)
  assert.equal(storage.getItem(DEMO_KEY), null)
})

test('penolakan token lama tidak membuang sesi baru atau cache demo', () => {
  const { session } = setup()
  session.loginDemo(demoResponse)
  const token = fakeJwt(START + HOUR)
  session.loginWithToken(token)

  session.expire('token-lama')
  assert.equal(session.token(), token)
  assert.equal(session.cachedDemo().token, 'demo-token')
})

test('isi penyimpanan yang rusak dianggap belum masuk', () => {
  const { session, storage } = setup()
  storage.setItem(SESSION_KEY, '{rusak')
  assert.equal(session.current(), null)
})

test('jwtExpiry membaca exp dan menolak token rusak', () => {
  assert.equal(jwtExpiry(fakeJwt(START)), START)
  assert.equal(jwtExpiry('bukan-jwt'), null)
})

test('callback menerima token dari fragment bila login dimulai di tab ini', () => {
  const { session } = setup()
  const token = fakeJwt(START + HOUR)
  session.beginOAuth()

  assert.deepEqual(completeOAuth(session, { hash: `#access_token=${token}`, search: '' }), { ok: true })
  assert.equal(session.token(), token)
  assert.equal(session.current().demo, false)
})

test('callback menolak token yang datang tanpa diminta', () => {
  const { session } = setup()
  const result = completeOAuth(session, { hash: `#access_token=${fakeJwt(START + HOUR)}`, search: '' })
  assert.equal(result.ok, false)
  assert.equal(session.token(), null)
})

test('callback menolak token rusak atau kedaluwarsa', () => {
  for (const hash of ['#access_token=rusak', `#access_token=${fakeJwt(START - HOUR)}`, '']) {
    const { session } = setup()
    session.beginOAuth()
    assert.equal(completeOAuth(session, { hash, search: '' }).ok, false)
    assert.equal(session.token(), null)
  }
})

test('callback hanya menampilkan pesan error yang dikenal', () => {
  const { session } = setup()
  const known = completeOAuth(session, { hash: '', search: '?error=Email+sudah+terdaftar' })
  assert.equal(known.message, 'Email sudah terdaftar')

  const unknown = completeOAuth(session, { hash: '', search: '?error=Transfer+ke+rekening+123' })
  assert.doesNotMatch(unknown.message, /rekening/)
})
