import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createApi } from '../src/lib/api.js'

// Zona diatur sebelum modul dimuat, karena formatter tanggal dibuat saat impor.
// New York dipakai untuk formatDate: salah baca sebagai UTC hanya terlihat di barat UTC.
process.env.TZ = 'America/New_York'
const { browserTimeZone, fillTrend, formatDate, periodRange, rangeQuery, toDateInput, toTimestamp } =
  await import('../src/lib/format.js')

test('formatDate tidak menggeser tanggal tanpa jam', () => {
  assert.equal(formatDate('2027-03-01'), '1 Mar 2027')
})

for (const [zone, hours] of [
  ['Asia/Jayapura', [0, 3, 8]],
  ['Asia/Jakarta', [0, 3, 6]],
]) {
  test(`${zone}: dini hari tanggal 1 sudah masuk bulan baru`, () => {
    process.env.TZ = zone
    assert.equal(browserTimeZone(), zone)

    for (const hour of hours) {
      const now = new Date(2027, 2, 1, hour, 30)
      assert.equal(now.getUTCMonth(), 1, 'di UTC masih Februari')

      assert.deepEqual(rangeQuery(periodRange('month', now)), { start_date: '2027-03-01', end_date: '2027-03-01' })
      assert.deepEqual(rangeQuery(periodRange('last-month', now)), {
        start_date: '2027-02-01',
        end_date: '2027-02-28',
      })
      assert.equal(toDateInput(now), '2027-03-01')
      assert.equal(toTimestamp('2027-03-01', now), now.toISOString())
      assert.deepEqual(fillTrend([{ date: '2027-03-01', total_amount: 5 }], periodRange('month', now)), [
        { date: '2027-03-01', total: 5 },
      ])
    }
  })
}

function capture(zone) {
  const urls = []
  const api = createApi({
    baseUrl: 'http://api.test',
    session: { token: () => 'abc' },
    fetch: async (url) => {
      urls.push(new URL(url))
      return { ok: true, status: 200, json: async () => null }
    },
    onUnauthorized: () => {},
    timeZone: () => zone,
  })
  const range = { start_date: '2027-03-01', end_date: '2027-03-31' }
  const run = () =>
    Promise.all([api.summary(range), api.expensesByCategory(range), api.dailyTrend(range), api.createDemo()])
  return { urls, run }
}

test('zona waktu dikirim ke dashboard dan pembuatan akun demo', async () => {
  const { urls, run } = capture('Asia/Jayapura')
  await run()
  assert.equal(urls.length, 4)
  for (const url of urls) assert.equal(url.searchParams.get('tz'), 'Asia/Jayapura', url.pathname)
  assert.equal(urls[0].searchParams.get('start_date'), '2027-03-01')
})

test('zona yang tidak diketahui tidak dikirim', async () => {
  const { urls, run } = capture(undefined)
  await run()
  for (const url of urls) assert.equal(url.searchParams.has('tz'), false, url.pathname)
})
