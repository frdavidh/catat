import { amountToInput, parseAmount, toDateInput, toTimestamp } from './format.js'

export const TYPES = [
  { value: 'EXPENSE', label: 'Pengeluaran' },
  { value: 'INCOME', label: 'Pemasukan' },
]

export function emptyForm(now = new Date()) {
  return { type: 'EXPENSE', categoryId: '', amount: '', description: '', date: toDateInput(now) }
}

export function formFromTransaction(transaction) {
  return {
    type: transaction.type,
    categoryId: transaction.category_id ?? '',
    amount: amountToInput(transaction.amount),
    description: transaction.description,
    date: toDateInput(new Date(transaction.transaction_date)),
  }
}

// categoryForType dipakai saat jenis diganti: kategori lama tidak berlaku untuk
// jenis lain, dan kembali terpilih bila jenisnya dikembalikan.
export function categoryForType(type, original) {
  return original && original.type === type ? (original.category_id ?? '') : ''
}

// categoryOptions menyusun pilihan kategori untuk jenis yang sedang dipilih.
export function categoryOptions(categories, type, original) {
  const options = categories
    .filter((category) => category.type === type)
    .map((category) => ({ value: category.id, label: category.name }))

  const originalId = original?.type === type ? original.category_id : null
  if (originalId != null && !options.some((option) => option.value === originalId)) {
    options.push({ value: originalId, label: 'Kategori sudah dihapus' })
  }

  // Server tidak bisa melepas kategori dari transaksi, jadi "Tanpa kategori"
  // hanya ditawarkan bila memang belum ada kategori.
  if (!original || original.category_id == null) {
    options.unshift({ value: '', label: 'Tanpa kategori' })
  }
  return options
}

export function validateForm(form, original) {
  const errors = {}
  if (!parseAmount(form.amount)) {
    const digits = form.amount.split(',')[0].replace(/\D/g, '').replace(/^0+/, '')
    if (!form.amount.trim()) errors.amount = 'Masukkan nominal'
    else if (digits.length > 15) errors.amount = 'Nominal paling banyak 15 digit.'
    else errors.amount = 'Isi jumlah lebih dari 0, contoh: 50.000 atau 12.500,50.'
  }
  if (!form.date) errors.date = 'Pilih tanggal.'
  // Tanpa kategori baru, server mempertahankan kategori dari jenis sebelumnya.
  if (original && form.type !== original.type && original.category_id != null && form.categoryId === '') {
    errors.categoryId = 'Pilih kategori untuk jenis yang baru.'
  }
  return errors
}

export function createPayload(form, now = new Date()) {
  const payload = {
    type: form.type,
    amount: parseAmount(form.amount),
    description: form.description.trim(),
    transaction_date: toTimestamp(form.date, now),
  }
  if (form.categoryId !== '') payload.category_id = form.categoryId
  return payload
}

// updatePayload hanya berisi field yang berubah. category_id lama tidak dikirim
// ulang karena server menolak kategori yang sudah dihapus.
export function updatePayload(form, original, now = new Date()) {
  const before = formFromTransaction(original)
  const payload = {}

  if (form.type !== before.type) payload.type = form.type
  if (form.categoryId !== '' && form.categoryId !== before.categoryId) payload.category_id = form.categoryId
  if (Number(parseAmount(form.amount)) !== Number(original.amount)) payload.amount = parseAmount(form.amount)
  if (form.description.trim() !== before.description) payload.description = form.description.trim()
  if (form.date !== before.date) payload.transaction_date = toTimestamp(form.date, now)

  return payload
}

export function categoryName(transaction, names) {
  if (transaction.category_id == null) return 'Tanpa Kategori'
  return names.get(transaction.category_id) ?? 'Kategori sudah dihapus'
}

export const transactionTitle = (transaction) =>
  transaction.description || (transaction.type === 'INCOME' ? 'Pemasukan' : 'Pengeluaran')

// groupByDay mengelompokkan menurut tanggal lokal, dengan urutan daftar aslinya.
export function groupByDay(transactions) {
  const groups = new Map()
  for (const transaction of transactions) {
    const day = toDateInput(new Date(transaction.transaction_date))
    if (!groups.has(day)) groups.set(day, [])
    groups.get(day).push(transaction)
  }
  return [...groups].map(([day, items]) => ({ day, items }))
}
