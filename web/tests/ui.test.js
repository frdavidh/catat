import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { createApi, errorMessage } from '../src/lib/api.js'
import { pieSegments } from '../src/lib/chart.js'
import { compactRupiah, greeting, groupAmount, longDayLabel, periodRange, shortDayLabel, toDateInput } from '../src/lib/format.js'
import { DESCRIPTION_MAX, NAME_MAX } from '../src/lib/limits.js'
import { countAll, loadPages } from '../src/lib/pagination.js'
import { expiredNotice, isAdminToken } from '../src/lib/session.js'
import { categoryName, groupByDay, transactionTitle, validateForm, emptyForm } from '../src/lib/transaction.js'

const rows = (from, count) => Array.from({ length: count }, (_, i) => ({ id: from + i }))

test('loadPages menggabungkan halaman dan berhenti di halaman yang tidak penuh', async () => {
  const pages = { 1: rows(1, 2), 2: rows(3, 2), 3: rows(5, 1) }
  const fetchPage = async (page) => pages[page] ?? []

  const first = await loadPages(fetchPage, 1, 2)
  assert.deepEqual([first.rows.length, first.pages, first.hasMore], [2, 1, true])
  const all = await loadPages(fetchPage, 9, 2)
  assert.deepEqual([all.rows.length, all.pages, all.hasMore], [5, 3, false])
})

test('loadPages tidak menduplikasi baris yang bergeser antar halaman', async () => {
  const fetchPage = async (page) => (page === 1 ? rows(1, 2) : rows(2, 2))
  assert.deepEqual((await loadPages(fetchPage, 2, 2)).rows.map((r) => r.id), [1, 2, 3])
})

test('countAll memberi tanda bila melewati batas halaman', async () => {
  let next = 0
  const endless = async (page, size) => rows(next++ * size, size)
  assert.deepEqual(await countAll(endless, 10, 3), { count: 30, more: true })
  assert.deepEqual(await countAll(async () => rows(1, 4), 10, 3), { count: 4, more: false })
})

test('periode 7 hari mencakup hari ini dan enam hari sebelumnya', () => {
  const { start, end } = periodRange('7d', new Date(2027, 0, 2, 9))
  assert.deepEqual([toDateInput(start), toDateInput(end)], ['2026-12-27', '2027-01-02'])
})

test('sapaan menurut jam', () => {
  assert.deepEqual([0, 12, 17, 20].map(greeting), ['Pagi', 'Siang', 'Sore', 'Malam'])
})

test('label hari ini dan kemarin melewati pergantian tahun', () => {
  const now = new Date(2027, 0, 1, 8)
  assert.equal(shortDayLabel('2027-01-01', now), 'Hari ini')
  assert.equal(longDayLabel(new Date(2026, 11, 31, 23).toISOString(), now), 'Kemarin')
  assert.equal(shortDayLabel('2026-12-30', now), '30 Des')
  assert.equal(longDayLabel('2026-12-30', now), 'Rabu, 30 Desember')
})

test('rupiah ringkas', () => {
  assert.equal(compactRupiah(1250000), 'Rp1.3jt')
  assert.equal(compactRupiah(15000), 'Rp15rb')
  assert.equal(compactRupiah(500).replace(/\s/g, ''), 'Rp500')
})

test('pemisah ribuan saat mengetik', () => {
  const cases = { '': '', 1000: '1.000', '1.0000': '10.000', 'Rp 1.250.000,50': '1.250.000,50', '12,': '12,', '1,23456': '1,2345' }
  for (const [input, expected] of Object.entries(cases)) assert.equal(groupAmount(input), expected, input)
})

test('pesan nominal kosong dan tidak valid dibedakan', () => {
  assert.equal(validateForm(emptyForm()).amount, 'Masukkan nominal')
  assert.match(validateForm({ ...emptyForm(), amount: '0' }).amount, /lebih dari 0/)
})

test('segmen donat: proporsi, satu kategori penuh, dan daftar kosong', () => {
  const two = pieSegments([
    { category_name: 'A', total_amount: 3 },
    { category_name: 'B', total_amount: 1 },
  ])
  assert.deepEqual(two.map((s) => s.percentage), [75, 25])

  const [full] = pieSegments([{ category_name: 'A', total_amount: 10 }])
  // Titik awal dan akhir harus berbeda agar busurnya tergambar.
  const [, start, end] = /L (.+?) A 80 80 0 1 1 (.+?) Z/.exec(full.path)
  assert.notEqual(start, end)
  assert.deepEqual(pieSegments([]), [])
})

test('judul, kategori, dan pengelompokan per tanggal lokal', () => {
  const names = new Map([[1, 'Makanan']])
  assert.equal(categoryName({ category_id: 1 }, names), 'Makanan')
  assert.equal(categoryName({ category_id: null }, names), 'Tanpa Kategori')
  assert.equal(categoryName({ category_id: 9 }, names), 'Kategori sudah dihapus')
  assert.equal(transactionTitle({ description: '', type: 'INCOME' }), 'Pemasukan')

  const at = (day, hour) => ({ transaction_date: new Date(2027, 0, day, hour).toISOString() })
  const groups = groupByDay([at(2, 23), at(2, 0), at(1, 23)])
  assert.deepEqual(groups.map((g) => [g.day, g.items.length]), [['2027-01-02', 2], ['2027-01-01', 1]])
})

test('role admin dibaca dari token', () => {
  const token = (role) => `x.${Buffer.from(JSON.stringify({ role })).toString('base64url')}.y`
  assert.equal(isAdminToken(token('ADMIN')), true)
  assert.equal(isAdminToken(token('USER')), false)
  assert.equal(isAdminToken('rusak'), false)
})

test('pesan server ber-code ditampilkan apa adanya', () => {
  assert.equal(
    errorMessage(403, { error: 'batas 300 transaksi untuk akun demo sudah tercapai', code: 'quota_exceeded' }),
    'Batas 300 transaksi untuk akun demo sudah tercapai.',
  )
  assert.equal(
    errorMessage(400, { error: 'deskripsi paling banyak 500 karakter', code: 'invalid_input' }),
    'Deskripsi paling banyak 500 karakter.',
  )
  // Tanpa code, pesan server berbahasa Inggris tidak ditampilkan.
  assert.equal(errorMessage(400, { error: 'Key: x' }), 'Data tidak valid. Periksa kembali isian.')
  assert.equal(errorMessage(403, { error: 'permission denied' }), 'Anda tidak punya akses.')
  assert.equal(errorMessage(500, { error: 'terjadi kesalahan di server' }), 'Terjadi kesalahan di server. Coba lagi nanti.')
})

test('penolakan dari Nginx tanpa isi JSON tetap punya pesan jelas', () => {
  assert.equal(errorMessage(413, null), 'Isian terlalu besar untuk dikirim.')
  assert.equal(errorMessage(429, null), 'Terlalu banyak permintaan. Tunggu sebentar lalu coba lagi.')
})

test('quota mengambil pemakaian akun', async () => {
  const calls = []
  const api = createApi({
    baseUrl: '/api',
    session: { token: () => 't', expire() {} },
    fetch: async (url) => {
      calls.push(url)
      return { ok: true, status: 200, json: async () => ({ demo: true }) }
    },
    onUnauthorized() {},
  })
  assert.deepEqual(await api.quota(), { demo: true })
  assert.deepEqual(calls, ['/api/user/quota'])
})

test('pesan sesi berakhir membedakan akun demo', () => {
  assert.match(expiredNotice({ demo: true }), /Akun demo/)
  assert.equal(expiredNotice({ demo: false }), 'Sesi berakhir. Silakan masuk lagi.')
  assert.equal(expiredNotice(), 'Sesi berakhir. Silakan masuk lagi.')
})

test('nominal lebih dari 15 digit disebut batasnya', () => {
  const form = { type: 'EXPENSE', categoryId: '', date: '2027-01-01', description: '' }
  assert.equal(validateForm({ ...form, amount: '1.000.000.000.000.000' }).amount, 'Nominal paling banyak 15 digit.')
  assert.equal(validateForm({ ...form, amount: '999.999.999.999.999' }).amount, undefined)
  assert.match(validateForm({ ...form, amount: '0' }).amount, /lebih dari 0/)
})

test('batas isian sama dengan server', () => {
  const server = readFileSync(new URL('../../api/limits.go', import.meta.url), 'utf8')
  assert.equal(Number(server.match(/maxDescriptionLength = (\d+)/)[1]), DESCRIPTION_MAX)
  assert.equal(Number(server.match(/maxNameLength\s+= (\d+)/)[1]), NAME_MAX)
})
