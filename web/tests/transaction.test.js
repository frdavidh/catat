import assert from 'node:assert/strict'
import { test } from 'node:test'
import { categoryUpdatePayload } from '../src/lib/category.js'
import { loadPage } from '../src/lib/pagination.js'
import {
  categoryForType,
  categoryOptions,
  createPayload,
  emptyForm,
  formFromTransaction,
  updatePayload,
  validateForm,
} from '../src/lib/transaction.js'

const original = {
  id: 9,
  type: 'EXPENSE',
  category_id: 1,
  amount: 50000,
  description: 'Makan siang',
  transaction_date: new Date(2027, 0, 10, 12).toISOString(),
}
const categories = [
  { id: 1, type: 'EXPENSE', name: 'Makanan' },
  { id: 2, type: 'EXPENSE', name: 'Transportasi' },
  { id: 3, type: 'INCOME', name: 'Gaji' },
]

test('update tanpa perubahan tidak mengirim apa pun', () => {
  assert.deepEqual(updatePayload(formFromTransaction(original), original), {})
})

test('category_id hanya dikirim bila berubah', () => {
  const form = { ...formFromTransaction(original), amount: '60.000' }
  assert.deepEqual(updatePayload(form, original), { amount: '60000' })

  form.categoryId = 2
  assert.deepEqual(updatePayload(form, original), { amount: '60000', category_id: 2 })
})

test('keterangan yang dikosongkan tetap dikirim', () => {
  const form = { ...formFromTransaction(original), description: '  ' }
  assert.deepEqual(updatePayload(form, original), { description: '' })
})

test('tanggal yang diubah dikirim sebagai RFC3339', () => {
  const form = { ...formFromTransaction(original), date: '2027-01-09' }
  assert.deepEqual(updatePayload(form, original), {
    transaction_date: new Date(2027, 0, 9, 12).toISOString(),
  })
})

test('ganti jenis mewajibkan kategori baru', () => {
  const form = { ...formFromTransaction(original), type: 'INCOME' }
  form.categoryId = categoryForType('INCOME', original)
  assert.equal(form.categoryId, '')
  assert.ok(validateForm(form, original).categoryId)

  form.categoryId = 3
  assert.deepEqual(validateForm(form, original), {})
  assert.deepEqual(updatePayload(form, original), { type: 'INCOME', category_id: 3 })
  assert.equal(categoryForType('EXPENSE', original), 1)
})

test('kategori yang sudah dihapus tetap terpilih tanpa dikirim ulang', () => {
  const withDeleted = { ...original, category_id: 99 }
  const options = categoryOptions(categories, 'EXPENSE', withDeleted)
  assert.deepEqual(options.at(-1), { value: 99, label: 'Kategori sudah dihapus' })

  const form = { ...formFromTransaction(withDeleted), amount: '1' }
  assert.equal(updatePayload(form, withDeleted).category_id, undefined)
})

test('"Tanpa kategori" hanya ada bila belum ada kategori', () => {
  const hasNone = (options) => options.some((option) => option.value === '')
  assert.equal(hasNone(categoryOptions(categories, 'EXPENSE', null)), true)
  assert.equal(hasNone(categoryOptions(categories, 'EXPENSE', original)), false)
  assert.equal(hasNone(categoryOptions(categories, 'INCOME', original)), false)
  assert.equal(hasNone(categoryOptions(categories, 'EXPENSE', { ...original, category_id: null })), true)
})

test('transaksi baru tanpa kategori tidak mengirim category_id', () => {
  const now = new Date(2027, 0, 15, 8, 30)
  const form = { ...emptyForm(now), amount: '15.000', description: ' Parkir ' }
  assert.deepEqual(createPayload(form, now), {
    type: 'EXPENSE',
    amount: '15000',
    description: 'Parkir',
    transaction_date: now.toISOString(),
  })
})

test('validasi jumlah dan tanggal', () => {
  const errors = validateForm({ ...emptyForm(), amount: 'nol', date: '' })
  assert.ok(errors.amount)
  assert.ok(errors.date)
})

test('update kategori mempertahankan icon dan jenis', () => {
  const category = { id: 1, type: 'EXPENSE', name: 'Lama', icon_url: 'food' }
  assert.deepEqual(categoryUpdatePayload(category, ' Baru '), {
    name: 'Baru',
    type: 'EXPENSE',
    icon_url: 'food',
  })
})

test('pagination mundur bila halaman berikutnya ternyata kosong', async () => {
  const pages = { 1: [1, 2], 2: [] }
  const fetchPage = async (page) => pages[page] ?? []

  assert.deepEqual(await loadPage(fetchPage, 1, 2), { rows: [1, 2], page: 1, hasNext: true })
  assert.deepEqual(await loadPage(fetchPage, 2, 2), { rows: [1, 2], page: 1, hasNext: false })
  assert.deepEqual(await loadPage(async () => [], 1, 2), { rows: [], page: 1, hasNext: false })
})
